package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	teamSettingsView     = `{"id":"42","name":"Team","kind":"team","tagline":"","logoColor":"blue","ownerUserID":null,"ownerTeamID":"7"}`
	personalSettingsView = `{"id":"42","name":"Private","kind":"personal","tagline":"","logoColor":"pink","ownerUserID":"9","ownerTeamID":null}`
)

// Replace database I/O, keeping sessionTransport, sessionTx, SQLC scans and
// workspaceMembership in the request path.
type settingsStore struct {
	db.Store
	scenario string
}

func (s settingsStore) GetBoundBrowserSession(context.Context, db.GetBoundBrowserSessionParams) (db.UserSession, error) {
	return db.UserSession{ID: 5, UserID: 9}, nil
}
func (s settingsStore) GetSessionUser(context.Context, []byte) (db.User, error) {
	return db.User{ID: 9, Email: "fixture@example.invalid"}, nil
}
func (s settingsStore) ExecTx(_ context.Context, fn func(*db.Queries) error) error {
	if err := fn(db.New(settingsTx{scenario: s.scenario})); err != nil {
		return err
	}
	if s.scenario == "commit failure" {
		return errors.New("private commit failure")
	}
	return nil
}

type settingsTx struct {
	pgx.Tx
	scenario string
}

func (tx settingsTx) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	if !strings.Contains(sql, "pg_advisory_xact_lock") {
		panic("unexpected exec")
	}
	return pgconn.CommandTag{}, nil
}

func (tx settingsTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	mode := tx.scenario
	member := membershipDB{missing: mode == "missing", role: "member"}
	if mode == "non-member" {
		member.role = ""
	}
	if mode == "personal" {
		member.role = "owner"
	}
	return membershipRow(func(dest ...any) error {
		switch {
		case strings.HasPrefix(sql, "-- name: GetActiveSession "):
			if mode == "revoked" {
				return pgx.ErrNoRows
			}
			*dest[0].(*int64) = 5
			*dest[1].(*int64) = 9
		case mode == "personal" && strings.HasPrefix(sql, "-- name: GetWorkspaceTeamID "):
			*dest[0].(*int64) = 0
		case mode == "personal" && strings.HasPrefix(sql, "-- name: GetWorkspaceKind "):
			*dest[0].(*string) = "personal"
		case strings.HasPrefix(sql, "-- name: GetWorkspaceView "):
			if mode == "missing" || mode == "non-member" || mode == "revoked" {
				panic("view read before authorization")
			}
			if mode == "database failure" {
				return errors.New("private database failure")
			}
			view := teamSettingsView
			if mode == "invalid JSON view" {
				view = `{"name":"private"`
			}
			if mode == "personal" {
				view = personalSettingsView
			}
			*dest[0].(*[]byte) = []byte(view)
		case strings.HasPrefix(sql, "-- name: GetActiveWorkspaceGrantDeadline "):
			if mode == "personal" || args[0] != int64(42) || args[1] != int64(5) {
				panic("wrong grant scope")
			}
			if mode != "grant" && mode != "invalid deadline" {
				return pgx.ErrNoRows
			}
			year := 2030
			if mode == "invalid deadline" {
				year = 10000 // Valid PostgreSQL timestamp, outside RFC 3339.
			}
			*dest[0].(*pgtype.Timestamptz) = pgtype.Timestamptz{Time: time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true}
		default:
			if strings.HasPrefix(sql, "-- name: GetWorkspaceRole ") && (args[0] != int64(9) || args[1] != int64(42)) {
				panic("wrong membership scope")
			}
			return member.QueryRow(ctx, sql, args...).Scan(dest...)
		}
		return nil
	})
}

func TestWorkspaceSettingsContract(t *testing.T) {
	const team = `{"workspace":` + teamSettingsView + `,"role":"member"}`
	const missing = `{"status":"workspace_not_found"}`
	const invalid = `{"status":"invalid_session"}`
	const failure = `{"status":"internal_error"}`
	for _, tc := range []struct {
		name string
		code int
		want string
	}{
		{"personal", 200, `{"workspace":` + personalSettingsView + `,"role":"owner"}`},
		{"no grant", 200, team},
		{"grant", 200, `{"workspace":` + teamSettingsView + `,"role":"member","teamAccessExpiresAt":"2030-01-01T00:00:00Z"}`},
		{"bad id", 400, `{"status":"invalid_workspace"}`},
		{"no credentials", 401, invalid},
		{"wrong selector", 401, invalid},
		{"revoked", 401, invalid},
		{"foreign origin", 403, `{"status":"invalid_request_origin"}`},
		{"missing", 404, missing},
		{"non-member", 404, missing},
		{"database failure", 500, failure},
		{"commit failure", 500, failure},
		{"invalid deadline", 500, failure},
		{"invalid JSON view", 500, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &authService{store: settingsStore{scenario: tc.name}, timeout: time.Second, frontendURL: "http://localhost", cookieOnly: true}
			for name, handler := range map[string]http.Handler{
				"current":  a.sessionTransport(http.HandlerFunc(a.getWorkspaceSettings)),
				"parallel": a.parallelWorkspaceSettings(),
			} {
				t.Run(name, func(t *testing.T) {
					mux := http.NewServeMux()
					mux.Handle("GET /api/v1/me/workspaces/{id}/settings", handler)
					srv := httptest.NewServer(mux)
					defer srv.Close()
					id := "42"
					if tc.name == "bad id" {
						id = "042"
					}
					req, err := http.NewRequest("GET", srv.URL+"/api/v1/me/workspaces/"+id+"/settings", nil)
					if err != nil {
						t.Fatal(err)
					}
					if tc.name != "no credentials" {
						req.Header.Set(sessionSelectorHeader, "5")
						req.AddCookie(&http.Cookie{Name: "bescom-local-session", Value: strings.Repeat("A", 43)})
						req.AddCookie(&http.Cookie{Name: "bescom-local-context", Value: strings.Repeat("B", 42) + "A"})
					}
					if tc.name == "wrong selector" {
						req.Header.Set(sessionSelectorHeader, "6")
					}
					if tc.name == "foreign origin" {
						req.Header.Set("Origin", "https://other.invalid")
					}
					client := srv.Client()
					client.Timeout = 3 * time.Second
					resp, err := client.Do(req)
					if err != nil {
						t.Fatal(err)
					}
					defer resp.Body.Close()
					b, err := io.ReadAll(resp.Body)
					if err != nil {
						t.Fatal(err)
					}
					var got, want any
					media, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
					if err != nil || media != "application/json" || resp.Header.Get("Cache-Control") != "no-store" || resp.StatusCode != tc.code || json.Unmarshal(b, &got) != nil || json.Unmarshal([]byte(tc.want), &want) != nil || !reflect.DeepEqual(got, want) {
						t.Fatalf("HTTP %d headers=%v body=%s", resp.StatusCode, resp.Header, b)
					}
					t.Logf("HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(b)))
				})
			}
		})
	}
}
