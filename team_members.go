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

func validTeamMemberRole(role string) bool { return role == "admin" || role == "member" }

func teamRole(ctx context.Context, q *db.Queries, id, userID int64) (string, error) {
    if _, err := q.LockTeam(ctx, id); err != nil { return "", teamNotFound(err) }
    role, err := q.GetTeamRole(ctx, db.GetTeamRoleParams{TeamID:id, UserID:userID})
    if err != nil { return "", teamNotFound(err) }
    if role != "owner" && !validTeamMemberRole(role) { return "", requestProblem(404,"team_not_found") }
    return role,nil
}

func (a *authService) listTeamMembers(w http.ResponseWriter,r *http.Request) {
    id,ok:=workspaceID(r.PathValue("id")); if !ok {writeStatus(w,400,"invalid_team");return}
    a.workspaceRequest(w,r,"team_members_read",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        role,err:=teamRole(ctx,q,id,s.UserID);if err!=nil{return nil,err}
        members,err:=q.ListTeamMembers(ctx,id);if err!=nil{return nil,err}
        var invites [][]byte
        if role=="owner" {invites,err=q.ListTeamInvitations(ctx,id);if err!=nil{return nil,err}}
        return struct{Members []json.RawMessage `json:"members"`; Invitations []json.RawMessage `json:"invitations"`}{rawObjects(members),rawObjects(invites)},nil
    })
}

func (a *authService) inviteTeamMember(w http.ResponseWriter,r *http.Request) {
    id,ok:=workspaceID(r.PathValue("id"));if !ok{writeStatus(w,400,"invalid_team");return}
    var req struct{Identifier string `json:"identifier"`; Role string `json:"role"`}
    if !readAuthJSON(w,r,&req){return}
    if !validTeamMemberRole(req.Role){writeStatus(w,400,"invalid_member_role");return}
    a.workspaceRequest(w,r,"team_invite",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if _,err:=q.LockOwnedTeam(ctx,db.LockOwnedTeamParams{TeamID:id,UserID:s.UserID});err!=nil{return nil,teamNotFound(err)}
        identifier:=strings.TrimSpace(req.Identifier)
        var user db.User
        var err error
        if strings.Contains(identifier,"@"){
            identifier=normalizeEmail(identifier);if !validEmail(identifier){return nil,requestProblem(400,"invalid_invitation")}
            user,err=q.GetUserByEmail(ctx,identifier)
        }else{
            identifier=normalizeUsername(identifier);if !validUsername(identifier){return nil,requestProblem(400,"invalid_invitation")}
            user,err=q.GetUserByUsername(ctx,usernameValue(identifier))
        }
        if errors.Is(err,pgx.ErrNoRows){return nil,requestProblem(404,"invite_account_not_found")};if err!=nil{return nil,err}
        if !user.EmailVerifiedAt.Valid{return nil,requestProblem(404,"invite_account_not_found")}
        // Account closure takes this same row lock before removing references.
        if _,err=q.LockUserForDeletion(ctx,user.ID);err!=nil{
            if errors.Is(err,pgx.ErrNoRows){return nil,requestProblem(404,"invite_account_not_found")};return nil,err
        }
        // Recheck the originally selected identifier after waiting for the lock.
        if strings.Contains(identifier,"@"){current,e:=q.GetUserByEmail(ctx,identifier);if errors.Is(e,pgx.ErrNoRows){return nil,requestProblem(404,"invite_account_not_found")};if e!=nil{return nil,e};if current.ID!=user.ID{return nil,requestProblem(404,"invite_account_not_found")}}else{current,e:=q.GetUserByUsername(ctx,usernameValue(identifier));if errors.Is(e,pgx.ErrNoRows){return nil,requestProblem(404,"invite_account_not_found")};if e!=nil{return nil,e};if current.ID!=user.ID{return nil,requestProblem(404,"invite_account_not_found")}}
        invitation,err:=q.PutTeamInvitation(ctx,db.PutTeamInvitationParams{TeamID:id,InviterUserID:s.UserID,UserID:user.ID,Role:req.Role})
        if errors.Is(err,pgx.ErrNoRows){return nil,requestProblem(409,"already_team_member")};if err!=nil{return nil,err}
        return map[string]string{"id":strconv.FormatInt(invitation,10),"status":"invitation_created"},nil
    })
}

func (a *authService) listOwnTeamInvitations(w http.ResponseWriter,r *http.Request){
    a.workspaceRequest(w,r,"team_invitations_read",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        items,err:=q.ListOwnTeamInvitations(ctx,s.UserID);if err!=nil{return nil,err}
        return struct{Invitations []json.RawMessage `json:"invitations"`}{rawObjects(items)},nil
    })
}

func (a *authService) respondTeamInvitation(w http.ResponseWriter,r *http.Request){
    id,ok:=workspaceID(r.PathValue("id"));if !ok{writeStatus(w,400,"invalid_invitation");return}
    action:=r.PathValue("action");if action!="accept"&&action!="decline"{writeStatus(w,400,"invalid_invitation");return}
    a.workspaceRequest(w,r,"team_invitation_response",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        team,err:=q.GetInvitationTeam(ctx,db.GetInvitationTeamParams{ID:id,UserID:s.UserID});if errors.Is(err,pgx.ErrNoRows){return nil,requestProblem(404,"invitation_not_found")};if err!=nil{return nil,err}
        if _,err=q.LockTeam(ctx,team);err!=nil{return nil,teamNotFound(err)}
        status:="invitation_declined"
        if action=="accept"{
            n,err:=q.AcceptTeamInvitation(ctx,db.AcceptTeamInvitationParams{ID:id,TeamID:team,UserID:s.UserID});if err!=nil{return nil,err};if n!=1{return nil,requestProblem(409,"invitation_expired_or_changed")}
            if err=q.RecordSecurityEvent(ctx,db.RecordSecurityEventParams{UserID:s.UserID,Event:"workspace.membership_added"});err!=nil{return nil,err}
            status="invitation_accepted"
        }
        n,err:=q.ConsumeTeamInvitation(ctx,db.ConsumeTeamInvitationParams{ID:id,TeamID:team,UserID:s.UserID});if err!=nil{return nil,err};if n!=1{return nil,requestProblem(409,"invitation_expired_or_changed")}
        return map[string]string{"status":status,"teamID":strconv.FormatInt(team,10)},nil
    })
}

func (a *authService) revokeTeamInvitation(w http.ResponseWriter,r *http.Request){
    id,ok:=workspaceID(r.PathValue("id"));target,valid:=workspaceID(r.PathValue("invitationId"));if !ok||!valid{writeStatus(w,400,"invalid_invitation");return}
    a.workspaceRequest(w,r,"team_invitation_revoke",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if _,err:=q.LockOwnedTeam(ctx,db.LockOwnedTeamParams{TeamID:id,UserID:s.UserID});err!=nil{return nil,teamNotFound(err)}
        n,err:=q.RevokeTeamInvitation(ctx,db.RevokeTeamInvitationParams{ID:target,TeamID:id});if err!=nil{return nil,err};if n!=1{return nil,requestProblem(404,"invitation_not_found")}
        return map[string]string{"status":"invitation_revoked"},nil
    })
}

func (a *authService) changeTeamMemberRole(w http.ResponseWriter,r *http.Request){
    id,ok:=workspaceID(r.PathValue("id"));target,valid:=workspaceID(r.PathValue("userId"));if !ok||!valid{writeStatus(w,400,"invalid_member");return}
    var req struct{Role string `json:"role"`};if !readAuthJSON(w,r,&req){return}
    if !validTeamMemberRole(req.Role){writeStatus(w,400,"invalid_member_role");return}
    a.workspaceRequest(w,r,"team_member_role",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if _,err:=q.LockOwnedTeam(ctx,db.LockOwnedTeamParams{TeamID:id,UserID:s.UserID});err!=nil{return nil,teamNotFound(err)}
        if target==s.UserID{return nil,requestProblem(400,"invalid_member")}
        n,err:=q.ChangeTeamMemberRole(ctx,db.ChangeTeamMemberRoleParams{TeamID:id,UserID:target,Role:req.Role});if err!=nil{return nil,err};if n!=1{return nil,requestProblem(404,"member_not_found")}
        if err=q.RecordSecurityEvent(ctx,db.RecordSecurityEventParams{UserID:target,Event:"workspace.role_changed"});err!=nil{return nil,err}
        return map[string]string{"status":"team_member_updated"},nil
    })
}

func (a *authService) removeTeamMember(w http.ResponseWriter,r *http.Request){a.exitTeam(w,r,false)}
func (a *authService) leaveTeam(w http.ResponseWriter,r *http.Request){a.exitTeam(w,r,true)}

func (a *authService) exitTeam(w http.ResponseWriter,r *http.Request,self bool){
    id,ok:=workspaceID(r.PathValue("id"));if !ok{writeStatus(w,400,"invalid_team");return}
    var target int64
    if !self{target,ok=workspaceID(r.PathValue("userId"));if !ok{writeStatus(w,400,"invalid_member");return}}
    a.workspaceRequest(w,r,"team_member_remove",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if self{
            role,err:=teamRole(ctx,q,id,s.UserID);if err!=nil{return nil,err};if role=="owner"{return nil,requestProblem(409,"transfer_ownership_first")};target=s.UserID
        }else{
            if _,err:=q.LockOwnedTeam(ctx,db.LockOwnedTeamParams{TeamID:id,UserID:s.UserID});err!=nil{return nil,teamNotFound(err)}
            if target==s.UserID{return nil,requestProblem(400,"invalid_member")}
        }
        n,err:=q.RemoveTeamMember(ctx,db.RemoveTeamMemberParams{TeamID:id,UserID:target});if err!=nil{return nil,err};if n!=1{return nil,requestProblem(404,"member_not_found")}
        ids,err:=q.ListOwnedWorkspaceIDs(ctx,id);if err!=nil{return nil,err}
        for _,workspace:=range ids{if err=q.RevokeWorkspaceUserGrants(ctx,db.RevokeWorkspaceUserGrantsParams{WorkspaceID:workspace,UserID:target});err!=nil{return nil,err}}
        if err=q.RecordSecurityEvent(ctx,db.RecordSecurityEventParams{UserID:target,Event:"workspace.membership_removed"});err!=nil{return nil,err}
        return map[string]string{"status":"team_member_removed"},nil
    })
}

func (a *authService) revokeTeamSessions(w http.ResponseWriter,r *http.Request){
    id,ok:=workspaceID(r.PathValue("id"));if !ok{writeStatus(w,400,"invalid_team");return}
    a.workspaceRequest(w,r,"team_sessions_revoke",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if _,err:=teamRole(ctx,q,id,s.UserID);err!=nil{return nil,err}
        ids,err:=q.ListOwnedWorkspaceIDs(ctx,id);if err!=nil{return nil,err}
        for _,workspace:=range ids{if err=q.RevokeWorkspaceUserGrants(ctx,db.RevokeWorkspaceUserGrantsParams{WorkspaceID:workspace,UserID:s.UserID});err!=nil{return nil,err}}
        return map[string]string{"status":"team_sessions_revoked"},nil
    })
}
