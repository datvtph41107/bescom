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
		workspace, err := q.CreateTeamWorkspace(ctx, db.CreateTeamWorkspaceParams{
            TeamID: id, UserID: s.UserID, Name: req.Name, LogoColor: req.LogoColor,
        })
        if err != nil { return nil, err }
        return map[string]string{"id": strconv.FormatInt(id, 10), "workspaceID": strconv.FormatInt(workspace, 10), "status": "team_created"}, nil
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
		role, err := teamRole(ctx, q, id, s.UserID)
        if err != nil { return nil, err }
        item, err := q.GetUserTeam(ctx, db.GetUserTeamParams{TeamID: id, UserID: s.UserID})
		if err != nil {
			return nil, teamNotFound(err)
		}
		items, err := q.ListTeamWorkspaces(ctx, db.ListTeamWorkspacesParams{TeamID: id, UserID: s.UserID})
		if err != nil {
			return nil, err
		}
		members, err := q.ListTeamMembers(ctx,id)
        if err != nil { return nil, err }
        var invites [][]byte
        if role=="owner" { invites,err=q.ListTeamInvitations(ctx,id);if err!=nil{return nil,err} }
        return struct {
            Team json.RawMessage `json:"team"`
            Workspaces []json.RawMessage `json:"workspaces"`
            Members []json.RawMessage `json:"members"`
            Invitations []json.RawMessage `json:"invitations"`
        }{json.RawMessage(item),rawObjects(items),rawObjects(members),rawObjects(invites)},nil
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

// Explicit owner-confirmed deletion of a Team with no other members.
// Only current foundation workspace metadata and grants are removed; future
// learning-data persistence must add an explicit deletion/retention guard.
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
		// The Team row lock serializes membership and workspace operations.
        eligible, err := q.CanDeleteTeam(ctx, db.CanDeleteTeamParams{TeamID:id, UserID:s.UserID, Name:req.Name})
        if err != nil { return nil, err }
        if !eligible { return nil, requestProblem(http.StatusConflict, "team_name_or_membership_changed") }
        if err := q.DeleteTeamFoundationWorkspaces(ctx,id); err != nil { return nil, err }
        if err := q.RevokeAllTeamInvitations(ctx,id); err != nil { return nil, err }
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

func (a *authService) updateTeamProfile(w http.ResponseWriter, r *http.Request) {
    id, ok := workspaceID(r.PathValue("id"))
    if !ok { writeStatus(w,400,"invalid_team"); return }
    var req teamCreationRequest
    if !readAuthJSON(w,r,&req) { return }
    req.Name = strings.TrimSpace(req.Name)
    req.Tagline = strings.TrimSpace(req.Tagline)
    if !workspaceName(req.Name) || !validTeamTagline(req.Tagline) || !validTeamLogo(req.LogoColor) {
        writeStatus(w,400,"invalid_team_profile"); return
    }
    a.workspaceRequest(w,r,"team_profile_update",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if _,err:=q.LockOwnedTeam(ctx,db.LockOwnedTeamParams{TeamID:id,UserID:s.UserID});err!=nil{return nil,teamNotFound(err)}
        n,err:=q.UpdateCanonicalTeamProfile(ctx,db.UpdateCanonicalTeamProfileParams{TeamID:id,UserID:s.UserID,Name:req.Name,Tagline:req.Tagline,LogoColor:req.LogoColor})
        if err!=nil{return nil,err};if n!=1{return nil,requestProblem(409,"team_changed")}
        return map[string]string{"status":"team_updated"},nil
    })
}

func (a *authService) transferTeamOwnership(w http.ResponseWriter,r *http.Request){
    id,ok:=workspaceID(r.PathValue("id"));if !ok{writeStatus(w,400,"invalid_team");return}
    var req struct{TargetID string `json:"targetID"`; CurrentPassword string `json:"currentPassword"`}
    if !readAuthJSON(w,r,&req){return}
    target,valid:=workspaceID(req.TargetID)
    if !valid||!validCurrentPassword(req.CurrentPassword){writeStatus(w,400,"invalid_request");return}
    a.workspaceRequest(w,r,"team_transfer",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if _,err:=q.LockOwnedTeam(ctx,db.LockOwnedTeamParams{TeamID:id,UserID:s.UserID});err!=nil{return nil,teamNotFound(err)}
        if target==s.UserID{return nil,requestProblem(400,"invalid_member")}
        u,err:=q.GetUserByID(ctx,s.UserID);if err!=nil{return nil,err}
        if !u.PasswordHash.Valid{return nil,requestProblem(409,"password_not_set")}
        if !verifyPassword(req.CurrentPassword,u.PasswordHash.String){return nil,requestProblem(401,"invalid_credentials")}
        role,err:=q.GetTeamRole(ctx,db.GetTeamRoleParams{TeamID:id,UserID:target});if err!=nil{return nil,err}
        if !validTeamMemberRole(role){return nil,requestProblem(404,"member_not_found")}
        n,err:=q.TransferTeamOwner(ctx,db.TransferTeamOwnerParams{TeamID:id,UserID:s.UserID,TargetID:target});if err!=nil{return nil,err};if n!=1{return nil,requestProblem(409,"team_changed")}
        n,err=q.RemoveTeamMember(ctx,db.RemoveTeamMemberParams{TeamID:id,UserID:target});if err!=nil{return nil,err};if n!=1{return nil,requestProblem(409,"team_changed")}
        n,err=q.AddFormerTeamOwner(ctx,db.AddFormerTeamOwnerParams{TeamID:id,UserID:s.UserID});if err!=nil{return nil,err};if n!=1{return nil,requestProblem(409,"team_changed")}
        // Pending invitations were issued under the previous owner's authority.
        if err=q.RevokeAllTeamInvitations(ctx,id);err!=nil{return nil,err}
        for _,userID:=range []int64{s.UserID,target}{
            if err=q.RecordSecurityEvent(ctx,db.RecordSecurityEventParams{UserID:userID,Event:"workspace.owner_changed"});err!=nil{return nil,err}
        }
        return map[string]string{"status":"team_owner_transferred","ownerID":strconv.FormatInt(target,10)},nil
    })
}
