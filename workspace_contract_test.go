package main

import (
    "context"
    "errors"
    "testing"

    db "github.com/datvtph41107/bescom/db/sqlc"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

// Disposable fixture. The API transaction additionally records events and consumes the invitation.
func testTeamInvitationContract(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
    t.Helper()
    tx,err:=pool.Begin(ctx);if err!=nil{t.Fatal(err)};defer tx.Rollback(ctx)
    q:=db.New(tx)
    user:=func(email string)int64{
        var id int64
        if err:=tx.QueryRow(ctx,"INSERT INTO users(display_name,email,email_verified_at) VALUES ('Lab',$1,statement_timestamp()) RETURNING id",email).Scan(&id);err!=nil{t.Fatal(err)}
        return id
    }
    owner,recipient,outsider:=user("team-invite-owner@example.invalid"),user("team-invite-recipient@example.invalid"),user("team-invite-outsider@example.invalid")
    team,err:=q.CreateTeam(ctx,db.CreateTeamParams{UserID:owner,Name:"Fixture",LogoColor:"pink"});if err!=nil{t.Fatal(err)}
    if _,err=q.LockTeam(ctx,team);err!=nil{t.Fatal(err)}
    workspace,err:=q.CreateTeamWorkspace(ctx,db.CreateTeamWorkspaceParams{TeamID:team,UserID:owner,Name:"Speaking",LogoColor:"pink"});if err!=nil{t.Fatal(err)}
    personal,err:=q.CreatePersonalWorkspace(ctx,db.CreatePersonalWorkspaceParams{UserID:owner,Name:"Private"});if err!=nil{t.Fatal(err)}
    invite,err:=q.PutTeamInvitation(ctx,db.PutTeamInvitationParams{TeamID:team,InviterUserID:owner,UserID:recipient,Role:"member"});if err!=nil{t.Fatal(err)}
    if _,err=q.GetInvitationTeam(ctx,db.GetInvitationTeamParams{ID:invite,UserID:outsider});!errors.Is(err,pgx.ErrNoRows){t.Fatal("wrong recipient resolved invitation")}
    if role,err:=q.GetWorkspaceRole(ctx,db.GetWorkspaceRoleParams{WorkspaceID:workspace,UserID:recipient});err!=nil||role!=""{t.Fatal("pending invitation granted access")}
    if n,err:=q.AcceptTeamInvitation(ctx,db.AcceptTeamInvitationParams{ID:invite,TeamID:team,UserID:recipient});err!=nil||n!=1{t.Fatal("accept",err)}
    if n,err:=q.ConsumeTeamInvitation(ctx,db.ConsumeTeamInvitationParams{ID:invite,TeamID:team,UserID:recipient});err!=nil||n!=1{t.Fatal("consume",err)}
    if n,err:=q.AcceptTeamInvitation(ctx,db.AcceptTeamInvitationParams{ID:invite,TeamID:team,UserID:recipient});err!=nil||n!=0{t.Fatal("replay",err)}
    if role,err:=q.GetWorkspaceRole(ctx,db.GetWorkspaceRoleParams{WorkspaceID:workspace,UserID:recipient});err!=nil||role!="member"{t.Fatal("member cannot work",err)}
    if role,err:=q.GetWorkspaceRole(ctx,db.GetWorkspaceRoleParams{WorkspaceID:personal,UserID:recipient});err!=nil||role!=""{t.Fatal("personal access leaked",err)}
    if n,err:=q.RemoveTeamMember(ctx,db.RemoveTeamMemberParams{TeamID:team,UserID:recipient});err!=nil||n!=1{t.Fatal("remove",err)}
    if role,err:=q.GetWorkspaceRole(ctx,db.GetWorkspaceRoleParams{WorkspaceID:workspace,UserID:recipient});err!=nil||role!=""{t.Fatal("removed member retained access",err)}
}

func testWorkspaceDeletionGuard(t *testing.T,ctx context.Context,pool *pgxpool.Pool){
    t.Helper()
    tx,err:=pool.Begin(ctx);if err!=nil{t.Fatal(err)};defer tx.Rollback(ctx)
    q:=db.New(tx)
    user:=func(email string)int64{
        var id int64
        if err:=tx.QueryRow(ctx,"INSERT INTO users(display_name,email,email_verified_at) VALUES ('Lab',$1,statement_timestamp()) RETURNING id",email).Scan(&id);err!=nil{t.Fatal(err)}
        return id
    }
    owner,member:=user("delete-team-owner@example.invalid"),user("delete-team-member@example.invalid")
    team,err:=q.CreateTeam(ctx,db.CreateTeamParams{UserID:owner,Name:"Fixture",LogoColor:"pink"});if err!=nil{t.Fatal(err)}
    if _,err=tx.Exec(ctx,"INSERT INTO team_members(team_id,user_id,role) VALUES($1,$2,'member')",team,member);err!=nil{t.Fatal(err)}
    for _,id:=range []int64{owner,member}{if n,err:=q.DeleteCanonicalUser(ctx,id);err!=nil||n!=0{t.Fatal("identity with team reference must survive",err)}}
    if n,err:=q.RemoveTeamMember(ctx,db.RemoveTeamMemberParams{TeamID:team,UserID:member});err!=nil||n!=1{t.Fatal(err)}
    if n,err:=q.DeleteCanonicalUser(ctx,member);err!=nil||n!=1{t.Fatal("delete unreferenced identity",err)}
}
