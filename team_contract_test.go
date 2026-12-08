package main

import (
	"context"
	"errors"
	"testing"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Run only from the existing disposable authentication gate; roll back fixtures.
func testTeamFoundation(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal("begin team fixture")
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	user := func(email string) int64 {
		var id int64
		if err := tx.QueryRow(ctx, "INSERT INTO users(display_name,email,email_verified_at) VALUES ('Team lab',$1,statement_timestamp()) RETURNING id", email).Scan(&id); err != nil {
			t.Fatal("create team fixture user")
		}
		return id
	}
	owner, member, outsider := user("foundation-owner@example.invalid"), user("foundation-member@example.invalid"), user("foundation-outsider@example.invalid")
	team, err := q.CreateTeam(ctx, db.CreateTeamParams{UserID: owner, Name: "Independent team", LogoColor: "pink"})
	if err != nil {
		t.Fatal("create independent team", err)
	}
	if _, err := q.LockOwnedTeam(ctx, db.LockOwnedTeamParams{TeamID: team, UserID: owner}); err != nil {
		t.Fatal("lock team owner", err)
	}
	if _, err := q.LockOwnedTeam(ctx, db.LockOwnedTeamParams{TeamID: team, UserID: outsider}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("outsider acquired owner authority")
	}
	for _, name := range []string{"Personal English", "Technical reading"} {
		if _, err := q.CreatePersonalWorkspace(ctx, db.CreatePersonalWorkspaceParams{UserID: owner, Name: name}); err != nil {
			t.Fatal("create multiple personal workspaces", err)
		}
	}
	workspace, err := q.CreateTeamWorkspace(ctx, db.CreateTeamWorkspaceParams{TeamID: team, UserID: owner, Name: "Speaking", LogoColor: "blue"})
	if err != nil {
		t.Fatal("create team workspace", err)
	}
	if _, err := q.CreateTeamWorkspace(ctx, db.CreateTeamWorkspaceParams{TeamID: team, UserID: outsider, Name: "Denied", LogoColor: "blue"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("outsider created team workspace")
	}
	var ownershipOK bool
	if err := tx.QueryRow(ctx, "SELECT owner_user_id IS NULL AND owner_team_id=$2 FROM workspaces WHERE id=$1", workspace, team).Scan(&ownershipOK); err != nil || !ownershipOK {
		t.Fatal("workspace ownership not canonical")
	}
	if _, err := tx.Exec(ctx, "INSERT INTO team_members(team_id,user_id,role) VALUES ($1,$2,'member')", team, member); err != nil {
		t.Fatal("seed member fixture", err)
	}
	if role, err := q.GetWorkspaceRole(ctx, db.GetWorkspaceRoleParams{WorkspaceID: workspace, UserID: owner}); err != nil || role != "owner" {
		t.Fatal("owner cannot manage workspace")
	}
	if role, err := q.GetWorkspaceRole(ctx, db.GetWorkspaceRoleParams{WorkspaceID: workspace, UserID: member}); err != nil || role != "member" {
		t.Fatal("team membership did not supply working authority")
	}
	if rows, err := q.ListTeamWorkspaces(ctx, db.ListTeamWorkspacesParams{TeamID: team, UserID: member}); err != nil || len(rows) != 1 {
		t.Fatal("team membership did not supply workspace list")
	}
	if _, err := q.GetUserTeam(ctx, db.GetUserTeamParams{TeamID: team, UserID: outsider}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("outsider read team")
	}
	if n, err := q.DeleteEmptyTeam(ctx, db.DeleteEmptyTeamParams{TeamID: team, UserID: owner, Name: "Independent team"}); err != nil || n != 0 {
		t.Fatal("nonempty team deletion allowed")
	}
	if n, err := q.DeleteCanonicalUser(ctx, owner); err != nil || n != 0 {
		t.Fatal("team owner account deletion allowed")
	}
	if n, err := q.DeleteCanonicalUser(ctx, member); err != nil || n != 0 {
		t.Fatal("team member account deletion allowed")
	}
	if role, err := q.GetWorkspaceRole(ctx, db.GetWorkspaceRoleParams{WorkspaceID: workspace, UserID: outsider}); err != nil || role != "" {
        t.Fatal("outsider acquired workspace authority")
    }
}
