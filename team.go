package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/jackc/pgx/v5"
)

type teamCreationRequest struct {
	Name      string `json:"name"`
	Tagline   string `json:"tagline"`
	LogoColor string `json:"logoColor"`
}

// A Team has its own identity and canonical owner, independently of workspaces.
func (a *authService) createTeam(w http.ResponseWriter, r *http.Request) {
	var req teamCreationRequest
	if !readAuthJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Tagline = strings.TrimSpace(req.Tagline)
	if req.LogoColor == "" {
		req.LogoColor = "pink"
	}
	if !workspaceName(req.Name) || !validTeamTagline(req.Tagline) || !validTeamLogo(req.LogoColor) {
		writeStatus(w, http.StatusBadRequest, "invalid_team_profile")
		return
	}
	a.workspaceRequest(w, r, "team_create", func(ctx context.Context, q *db.Queries, s db.UserSession) (any, error) {
		id, err := q.CreateTeam(ctx, db.CreateTeamParams{
			UserID: s.UserID, Name: req.Name, Tagline: req.Tagline, LogoColor: req.LogoColor,
		})
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": strconv.FormatInt(id, 10), "status": "team_created"}, nil
	})
}

func (a *authService) listTeams(w http.ResponseWriter, r *http.Request) {
	a.workspaceRequest(w, r, "team_list", func(ctx context.Context, q *db.Queries, s db.UserSession) (any, error) {
		items, err := q.ListUserTeams(ctx, s.UserID)
		if err != nil {
			return nil, err
		}
		return struct {
			Teams []json.RawMessage `json:"teams"`
		}{Teams: rawObjects(items)}, nil
	})
}

func teamNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return requestProblem(http.StatusNotFound, "team_not_found")
	}
	return err
}

func (a *authService) getTeam(w http.ResponseWriter, r *http.Request) {
	id, ok := workspaceID(r.PathValue("id"))
	if !ok {
		writeStatus(w, http.StatusBadRequest, "invalid_team")
		return
	}
	a.workspaceRequest(w, r, "team_read", func(ctx context.Context, q *db.Queries, s db.UserSession) (any, error) {
		item, err := q.GetUserTeam(ctx, db.GetUserTeamParams{TeamID: id, UserID: s.UserID})
		if err != nil {
			return nil, teamNotFound(err)
		}
		items, err := q.ListTeamWorkspaces(ctx, db.ListTeamWorkspacesParams{TeamID: id, UserID: s.UserID})
		if err != nil {
			return nil, err
		}
		return struct {
			Team       json.RawMessage   `json:"team"`
			Workspaces []json.RawMessage `json:"workspaces"`
		}{Team: json.RawMessage(item), Workspaces: rawObjects(items)}, nil
	})
}

func (a *authService) createTeamWorkspace(w http.ResponseWriter, r *http.Request) {
	id, ok := workspaceID(r.PathValue("id"))
	if !ok {
		writeStatus(w, http.StatusBadRequest, "invalid_team")
		return
	}
	var req struct {
		Name      string `json:"name"`
		LogoColor string `json:"logoColor"`
	}
	if !readAuthJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.LogoColor == "" {
		req.LogoColor = "pink"
	}
	if !workspaceName(req.Name) || !validTeamLogo(req.LogoColor) {
		writeStatus(w, http.StatusBadRequest, "invalid_workspace")
		return
	}
	a.workspaceRequest(w, r, "team_workspace_create", func(ctx context.Context, q *db.Queries, s db.UserSession) (any, error) {
		if _, err := q.LockOwnedTeam(ctx, db.LockOwnedTeamParams{TeamID: id, UserID: s.UserID}); err != nil {
			return nil, teamNotFound(err)
		}
		workspace, err := q.CreateTeamWorkspace(ctx, db.CreateTeamWorkspaceParams{
			TeamID: id, UserID: s.UserID, Name: req.Name, LogoColor: req.LogoColor,
		})
		if err != nil {
			return nil, teamNotFound(err)
		}
		return map[string]string{
			"id": strconv.FormatInt(workspace, 10), "ownerTeamID": strconv.FormatInt(id, 10),
			"status": "workspace_created",
		}, nil
	})
}

// Empty-team deletion avoids permanently blocking account closure.
// Do not cascade through workspaces or other members.
func (a *authService) deleteTeam(w http.ResponseWriter, r *http.Request) {
	id, ok := workspaceID(r.PathValue("id"))
	if !ok {
		writeStatus(w, http.StatusBadRequest, "invalid_team")
		return
	}
	var req struct {
		Name            string `json:"name"`
		CurrentPassword string `json:"currentPassword"`
	}
	if !readAuthJSON(w, r, &req) {
		return
	}
	if !workspaceName(req.Name) || !validCurrentPassword(req.CurrentPassword) {
		writeStatus(w, http.StatusBadRequest, "invalid_request")
		return
	}
	a.workspaceRequest(w, r, "team_delete", func(ctx context.Context, q *db.Queries, s db.UserSession) (any, error) {
		if _, err := q.LockOwnedTeam(ctx, db.LockOwnedTeamParams{TeamID: id, UserID: s.UserID}); err != nil {
			return nil, teamNotFound(err)
		}
		u, err := q.GetUserByID(ctx, s.UserID)
		if err != nil {
			return nil, err
		}
		if !u.PasswordHash.Valid {
			return nil, requestProblem(http.StatusConflict, "password_not_set")
		}
		if !verifyPassword(req.CurrentPassword, u.PasswordHash.String) {
			return nil, requestProblem(http.StatusUnauthorized, "invalid_credentials")
		}
		n, err := q.DeleteEmptyTeam(ctx, db.DeleteEmptyTeamParams{TeamID: id, UserID: s.UserID, Name: req.Name})
		if err != nil {
			return nil, err
		}
		if n != 1 {
			return nil, requestProblem(http.StatusConflict, "team_name_or_membership_changed")
		}
		return map[string]string{"status": "team_deleted"}, nil
	})
}
