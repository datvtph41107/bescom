package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/jackc/pgx/v5"
)

func writeWorkspaceError(w http.ResponseWriter, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		writeStatus(w, http.StatusNotFound, "workspace_not_found")
		return
	}
	writeRequestError(w, "workspace operation", err)
}
func workspaceID(value string) (int64,bool) {
	if !validSessionSelector(value) {return 0,false}
	n,_:=strconv.ParseInt(value,10,64);return n,true
}
func workspaceName(value string) bool {
	return value!="" && utf8.ValidString(value) && utf8.RuneCountInString(value)<=100 && strings.IndexFunc(value,unicode.IsControl)==-1
}
func validTeamLogo(value string) bool {
	switch value {case "pink","orange","blue","purple","green":return true}
	return false
}
func validTeamTagline(value string) bool {
	return utf8.ValidString(value)&&utf8.RuneCountInString(value)<=140&&!strings.ContainsRune(value,0)
}
func rawObjects(values [][]byte) []json.RawMessage {
	out:=make([]json.RawMessage,0,len(values));for _,v:=range values {out=append(out,json.RawMessage(v))};return out
}

// All workspace mutations use the actor's active session, then the workspace
// Team row lock (when applicable), then workspace row lock. Membership is canonical in teams.
// Check access in the same transaction as each read/write, not in React.
func workspaceMembership(ctx context.Context,q *db.Queries,id,userID int64) (string,error) {
	teamID, err := q.GetWorkspaceTeamID(ctx,id)
    if err != nil { return "",err }
    if teamID != 0 {
        if _,err=q.LockTeam(ctx,teamID);err!=nil{return "",err}
    }
    if _, err := q.LockWorkspace(ctx, id); err != nil {
		return "", err
	}
	role, err := q.GetWorkspaceRole(ctx, db.GetWorkspaceRoleParams{WorkspaceID:id, UserID:userID})
	if err != nil { return "", err }
	// Ownership is resolved from the canonical User or Team owner.
	if role != "owner" && !validTeamMemberRole(role) { return "", requestProblem(http.StatusNotFound, "workspace_not_found") }
	return role, nil
}
func workspaceAccess(ctx context.Context, q *db.Queries, id int64, s db.UserSession, action string) (role, kind string, err error) {
	role, err = workspaceMembership(ctx, q, id, s.UserID)
	if err != nil { return "", "", err }
	kind, err = q.GetWorkspaceKind(ctx, id)
	if err != nil { return "", "", err }
	if kind != "team" && (kind != "personal" || role != "owner") {
		return "", "", requestProblem(http.StatusNotFound, "workspace_not_found")
	}
	// Leaving and revoking one's own grants remain possible after team access expires.
	if kind == "team" && action != "exit" {
		_, err := q.GetActiveWorkspaceGrantDeadline(ctx, db.GetActiveWorkspaceGrantDeadlineParams{WorkspaceID: id, SessionID: s.ID})
		if errors.Is(err, pgx.ErrNoRows) { return "", "", requestProblem(http.StatusForbidden, "team_access_required") }
		if err != nil { return "", "", err }
	}
	switch action {
	case "read", "exit":
		return role, kind, nil
	case "edit":
		if role == "owner" || validTeamMemberRole(role) { return role, kind, nil }
	case "admin":
		if role == "owner" { return role, kind, nil }
	}
	return "", "", requestProblem(http.StatusForbidden, "workspace_forbidden")
}
func (a *authService) workspaceRequest(w http.ResponseWriter,r *http.Request,operation string,fn func(context.Context,*db.Queries,db.UserSession)(any,error)) {
	a.workspaceRequestTx(w, r, operation, func(ctx context.Context, _ pgx.Tx, q *db.Queries, s db.UserSession) (any, error) {
		return fn(ctx, q, s)
	})
}

func (a *authService) workspaceRequestTx(w http.ResponseWriter, r *http.Request, operation string, fn func(context.Context, pgx.Tx, *db.Queries, db.UserSession) (any, error)) {
	var hash []byte
	var ok bool
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		hash, ok = bearerHash(r)
		if !ok { writeStatus(w, http.StatusUnauthorized, "invalid_session"); return }
	} else {
		hash, ok = a.securityActor(w, r, operation)
		if !ok { return }
		defer func(){ <-a.work }()
	}
	a.workspaceTransactionTx(w, r, hash, fn)
}

// Called after rate-limit admission. Sensitive operations recheck the password inside the transaction.
func (a *authService) workspaceTransaction(w http.ResponseWriter, r *http.Request, hash []byte, fn func(context.Context,*db.Queries,db.UserSession)(any,error)) {
	a.workspaceTransactionTx(w, r, hash, func(ctx context.Context, _ pgx.Tx, q *db.Queries, s db.UserSession) (any, error) {
		return fn(ctx, q, s)
	})
}

func (a *authService) workspaceTransactionTx(w http.ResponseWriter, r *http.Request, hash []byte, fn func(context.Context, pgx.Tx, *db.Queries, db.UserSession) (any, error)) {
	var result any
	active,err:=a.sessionTxRaw(r,hash,func(ctx context.Context,tx pgx.Tx,q *db.Queries,s db.UserSession) error {
		var err error;result,err=fn(ctx,tx,q,s);return err
	})
	if err!=nil {writeWorkspaceError(w,err);return}
	if !active {writeStatus(w,401,"invalid_session");return}
	authJSON(w,200,result)
}
// One read model for account/workspace selection. IDs retain their domain identity.
func (a *authService) listWorkspaces(w http.ResponseWriter,r *http.Request) {
    a.workspaceRequest(w,r,"workspace_list",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        items,err:=q.ListUserWorkspaces(ctx,s.UserID);if err!=nil{return nil,err}
        teams,err:=q.ListUserTeams(ctx,s.UserID);if err!=nil{return nil,err}
        invites,err:=q.ListOwnTeamInvitations(ctx,s.UserID);if err!=nil{return nil,err}
        return struct {
            Workspaces []json.RawMessage `json:"workspaces"`
            Teams []json.RawMessage `json:"teams"`
            Invitations []json.RawMessage `json:"invitations"`
        }{rawObjects(items),rawObjects(teams),rawObjects(invites)},nil
    })
}

func (a *authService) createWorkspace(w http.ResponseWriter,r *http.Request) {
    var req struct {Name string `json:"name"`; Kind string `json:"kind"`; LogoColor string `json:"logoColor"`}
    if !readAuthJSON(w,r,&req){return};req.Name=strings.TrimSpace(req.Name)
    if req.LogoColor==""{req.LogoColor="pink"}
    if !validTeamLogo(req.LogoColor)||!workspaceName(req.Name)||req.Kind!="personal"{writeStatus(w,400,"invalid_workspace");return}
    a.workspaceRequest(w,r,"workspace_create",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        id,err:=q.CreatePersonalWorkspace(ctx,db.CreatePersonalWorkspaceParams{UserID:s.UserID,Name:req.Name,LogoColor:req.LogoColor})
        if err!=nil{return nil,err}
        return map[string]string{"id":strconv.FormatInt(id,10),"status":"workspace_created"},nil
    })
}

func (a *authService) getWorkspace(w http.ResponseWriter,r *http.Request) {
    id,ok:=workspaceID(r.PathValue("id"));if !ok {writeStatus(w,400,"invalid_workspace");return}
    a.workspaceRequest(w,r,"workspace_read",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        role,kind,err:=workspaceAccess(ctx,q,id,s,"read");if err!=nil{return nil,err}
        view,err:=q.GetWorkspaceView(ctx,id);if err!=nil{return nil,err}
        result:=struct{
            Workspace json.RawMessage `json:"workspace"`
            Role string `json:"role"`
            TeamAccessExpiresAt *time.Time `json:"teamAccessExpiresAt,omitempty"`
        }{Workspace:json.RawMessage(view),Role:role}
        if kind=="team" {
            deadline,err:=q.GetActiveWorkspaceGrantDeadline(ctx,db.GetActiveWorkspaceGrantDeadlineParams{WorkspaceID:id,SessionID:s.ID})
            if errors.Is(err,pgx.ErrNoRows){return nil,requestProblem(403,"team_access_required")};if err!=nil{return nil,err}
            result.TeamAccessExpiresAt=&deadline.Time
        }
        return result,nil
    })
}

func (a *authService) changeWorkspace(w http.ResponseWriter,r *http.Request) {
    id,ok:=workspaceID(r.PathValue("id"));if !ok {writeStatus(w,400,"invalid_workspace");return}
    var req struct {Action string `json:"action"`;Name string `json:"name"`;CurrentPassword string `json:"currentPassword"`}
    if !readAuthJSON(w,r,&req){return}
    if req.Action!="rename"&&req.Action!="delete"{writeStatus(w,400,"invalid_workspace_action");return}
    if req.Action=="delete"&&!validCurrentPassword(req.CurrentPassword){writeStatus(w,400,"invalid_request");return}
    a.workspaceRequestTx(w,r,"workspace_change",func(ctx context.Context,tx pgx.Tx,q *db.Queries,s db.UserSession)(any,error){
        role,err:=workspaceMembership(ctx,q,id,s.UserID);if err!=nil{return nil,err}
        if role!="owner"{return nil,requestProblem(403,"workspace_forbidden")}
        kind,err:=q.GetWorkspaceKind(ctx,id);if err!=nil{return nil,err}
        var n int64
        switch req.Action {
        case "rename":
            req.Name=strings.TrimSpace(req.Name);if !workspaceName(req.Name){return nil,requestProblem(400,"invalid_workspace")}
            n,err=q.RenameWorkspace(ctx,db.RenameWorkspaceParams{ID:id,Name:req.Name})
        case "delete":
            if kind!="personal"{return nil,requestProblem(409,"team_owned_workspace")}
            u,e:=q.GetUserByID(ctx,s.UserID);if e!=nil{return nil,e}
            if !u.PasswordHash.Valid{return nil,requestProblem(409,"password_not_set")}
            if !verifyPassword(req.CurrentPassword,u.PasswordHash.String){return nil,requestProblem(401,"invalid_credentials")}
            count,e:=q.CountWorkspaceResources(ctx,id);if e!=nil{return nil,e}
            if count!=0{return nil,requestProblem(409,"workspace_not_empty")}
            var hasVocabulary bool
            if e=tx.QueryRow(ctx,"SELECT EXISTS (SELECT 1 FROM vocabulary_items WHERE origin_workspace_id=$1)",id).Scan(&hasVocabulary);e!=nil{return nil,e}
            if hasVocabulary{return nil,requestProblem(409,"workspace_not_empty")}
            n,err=q.DeletePersonalWorkspace(ctx,db.DeletePersonalWorkspaceParams{ID:id,UserID:s.UserID})
        }
        if err!=nil{return nil,err};if n!=1{return nil,requestProblem(409,"workspace_changed")}
        return map[string]string{"status":"workspace_updated"},nil
    })
}

// Issue once for a team/session, bounded by the original authentication time.
// Team authority, session and grant must all remain valid. No sliding team TTL.
func (a *authService) enterWorkspace(w http.ResponseWriter,r *http.Request) {
	id,ok:=workspaceID(r.PathValue("id"));if !ok {writeStatus(w,400,"invalid_workspace");return}
	a.workspaceRequest(w,r,"workspace_enter",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
		role, err := workspaceMembership(ctx, q, id, s.UserID)
		if err != nil { return nil, err }
		kind, err := q.GetWorkspaceKind(ctx, id)
		if err != nil { return nil, err }
		switch kind {
		case "personal":
			if role != "owner" { return nil, requestProblem(http.StatusNotFound, "workspace_not_found") }
			return map[string]string{"status":"workspace_access_active"}, nil
		case "team":
			// Continue to the non-renewable team grant checks.
		default:
			return nil, requestProblem(http.StatusNotFound, "workspace_not_found")
		}
		_,err=q.IssueWorkspaceGrant(ctx,db.IssueWorkspaceGrantParams{WorkspaceID:id,SessionID:s.ID})
		if err!=nil{return nil,err}
		deadline,err:=q.GetActiveWorkspaceGrantDeadline(ctx,db.GetActiveWorkspaceGrantDeadlineParams{WorkspaceID:id,SessionID:s.ID})
		if errors.Is(err,pgx.ErrNoRows){return nil,requestProblem(403,"team_access_expired")}
		if err!=nil{return nil,err}
		return map[string]any{"status":"workspace_access_active","teamAccessExpiresAt":deadline.Time},nil
	})
}

 // Workspace settings expose foundation metadata only, not working content.
func (a *authService) getWorkspaceSettings(w http.ResponseWriter,r *http.Request) {
    id,ok:=workspaceID(r.PathValue("id"));if !ok{writeStatus(w,400,"invalid_workspace");return}
    a.workspaceRequest(w,r,"workspace_settings_read",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        role,err:=workspaceMembership(ctx,q,id,s.UserID);if err!=nil{return nil,err}
        kind,err:=q.GetWorkspaceKind(ctx,id);if err!=nil{return nil,err}
        view,err:=q.GetWorkspaceView(ctx,id);if err!=nil{return nil,err}
        result:=struct{
            Workspace json.RawMessage `json:"workspace"`
            Role string `json:"role"`
            TeamAccessExpiresAt *time.Time `json:"teamAccessExpiresAt,omitempty"`
        }{Workspace:json.RawMessage(view),Role:role}
        if kind=="team" {
            deadline,err:=q.GetActiveWorkspaceGrantDeadline(ctx,db.GetActiveWorkspaceGrantDeadlineParams{WorkspaceID:id,SessionID:s.ID})
            if err==nil{result.TeamAccessExpiresAt=&deadline.Time}else if !errors.Is(err,pgx.ErrNoRows){return nil,err}
        }
        return result,nil
    })
}
