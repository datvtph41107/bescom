package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/jackc/pgx/v5"
)

// Stub only the SQL results. Exercise the real membership and error mapping
// without requiring a session, a transaction or a running PostgreSQL server.
type membershipDB struct {
	db.DBTX
	missing bool
	role    string
}

type membershipRow func(...any) error

func (r membershipRow) Scan(dest ...any) error { return r(dest...) }

func (m membershipDB) QueryRow(_ context.Context, query string, _ ...any) pgx.Row {
	return membershipRow(func(dest ...any) error {
		switch {
		case strings.HasPrefix(query, "-- name: GetWorkspaceTeamID "):
			if m.missing {
				return pgx.ErrNoRows
			}
			*dest[0].(*int64) = 7
		case strings.HasPrefix(query, "-- name: LockTeam "):
			*dest[0].(*int64) = 7
		case strings.HasPrefix(query, "-- name: LockWorkspace "):
			*dest[0].(*int64) = 42
		case strings.HasPrefix(query, "-- name: GetWorkspaceRole "):
			*dest[0].(*string) = m.role
		case strings.HasPrefix(query, "-- name: GetWorkspaceKind "):
			*dest[0].(*string) = "team"
		case strings.HasPrefix(query, "-- name: GetActiveWorkspaceGrantDeadline "):
			return pgx.ErrNoRows
		default:
			panic("unexpected membership query")
		}
		return nil
	})
}

func TestWorkspaceSettingsVisibility(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result membershipDB
	}{
		{"missing", membershipDB{missing: true}},
		{"non-member", membershipDB{}},
		{"member", membershipDB{role: "member"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			role, err := workspaceMembership(t.Context(), db.New(tc.result), 42, 9)
			if tc.result.role != "" {
				if err != nil || role != tc.result.role {
					t.Fatalf("role=%q err=%v", role, err)
				}
				return
			}
			if tc.result.missing {
				if !errors.Is(err, pgx.ErrNoRows) {
					t.Fatalf("expected missing row, got %v", err)
				}
			} else {
				var problem requestError
				if !errors.As(err, &problem) || problem.status != 404 || problem.code != "workspace_not_found" {
					t.Fatalf("unexpected membership error %v", err)
				}
			}
			rec := httptest.NewRecorder()
			writeWorkspaceError(rec, "workspace_settings_read", err)
			if rec.Code != http.StatusNotFound || rec.Body.String() != `{"status":"workspace_not_found"}`+"\n" ||
				rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("HTTP %d %q headers=%v", rec.Code, rec.Body.String(), rec.Header())
			}
			t.Logf("HTTP %d %s", rec.Code, rec.Body.String())
		})
	}
}

// Reading working content has an extra grant check beyond settings membership.
func TestWorkspaceContentWithoutGrant(t *testing.T) {
	q := db.New(membershipDB{role: "member"})
	_, _, err := workspaceAccess(t.Context(), q, 42, db.UserSession{UserID: 9}, "read")
	if err == nil {
		t.Fatal("content allowed without an active grant")
	}
	rec := httptest.NewRecorder()
	writeWorkspaceError(rec, "workspace_material_read", err)
	if rec.Code != http.StatusForbidden || rec.Body.String() != `{"status":"team_access_required"}`+"\n" {
		t.Fatalf("HTTP %d %q", rec.Code, rec.Body.String())
	}
	t.Logf("HTTP %d %s", rec.Code, rec.Body.String())
}
