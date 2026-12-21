package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	stdlog "log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/db"
	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/jackc/pgx/v5/pgconn"
)

type failedSettingsStore struct{ settingsStore }

func (s failedSettingsStore) GetBoundBrowserSession(ctx context.Context, p db.GetBoundBrowserSessionParams) (db.UserSession, error) {
	if s.scenario == "deadline" {
		return db.UserSession{}, fmt.Errorf("private pool: %w", context.DeadlineExceeded)
	}
	return s.settingsStore.GetBoundBrowserSession(ctx, p)
}

func (s failedSettingsStore) ExecTx(ctx context.Context, fn func(*db.Queries) error) error {
	err := s.settingsStore.ExecTx(ctx, fn)
	if s.scenario == "database failure" && err != nil {
		return fmt.Errorf("private query: %w", &pgconn.PgError{Code: "42703", Message: "private SQL", Detail: "private detail"})
	}
	return err
}

// An application error must be diagnosable even with no query or HTTP logger.
func TestWorkspaceDatabaseErrorOwnership(t *testing.T) {
	var legacy bytes.Buffer
	defer stdlog.SetOutput(stdlog.Writer())
	stdlog.SetOutput(&legacy)
	for _, tc := range []struct {
		scenario         string
		status           int
		operation, cause string
	}{
		{"no grant", 200, "", ""},
		{"revoked", 401, "", ""},
		{"missing", 404, "", ""},
		{"non-member", 404, "", ""},
		{"deadline", 500, "resolve browser session", "deadline"},
		{"database failure", 500, "workspace_settings_read", "SQLSTATE 42703"},
		{"commit failure", 500, "workspace_settings_read", "unknown"},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			var out bytes.Buffer
			writer := log.NewEventWriterBase("default", "memory", log.WriterMode{Level: log.ERROR})
			writer.OutputWriteCloser = util.NopCloser{Writer: &out}
			stop := log.StartDefault(writer)
			defer stop()
			cfg := setting.LogConfig{}
			if database.StartLogger(cfg.Database) != nil {
				t.Fatal("unexpected tracer")
			}
			logs := StartHTTPLoggers(cfg)
			a := &authService{store: failedSettingsStore{settingsStore{scenario: tc.scenario}}, timeout: time.Second, frontendURL: "http://localhost", cookieOnly: true}
			mux := http.NewServeMux()
			mux.Handle("GET /api/v1/me/workspaces/{id}/settings", a.parallelWorkspaceSettings())
			var ids []string
			for _, next := range []http.Handler{newRouter(a, http.NotFound), captureMatchedRoute(mux)} {
				req := settingsWriteRequest(t, "http://localhost")
				req.Header.Set("X-Request-ID", "private")
				rec := httptest.NewRecorder()
				ingress(Config{Environment: "local"}, logs, next).ServeHTTP(rec, req)
				id := rec.Header().Get("X-Request-ID")
				if rec.Code != tc.status || len(id) != 32 {
					t.Fatal(rec.Code, id)
				}
				if tc.status == 500 && rec.Body.String() != "{\"status\":\"internal_error\"}\n" {
					t.Fatal("changed public error")
				}
				ids = append(ids, id)
			}
			if !stop() {
				t.Fatal("log drain")
			}
			got := out.String()
			if tc.status != 500 {
				if got != "" {
					t.Fatal("unexpected operational error", got)
				}
				return
			}
			if strings.Contains(got, "private") || strings.Count(got, "[E]") != len(ids) ||
				strings.Count(got, "operation="+fmt.Sprintf("%q", tc.operation)) != len(ids) || strings.Count(got, tc.cause) != len(ids) {
				t.Fatal("wrong or unsafe diagnostic", got)
			}
			for _, id := range ids {
				if strings.Count(got, "request_id="+id) != 1 {
					t.Fatal("missing or duplicate diagnostic", got)
				}
			}
		})
	}
	if strings.Contains(legacy.String(), "auth request_id=") {
		t.Fatal("authFailure bypassed the default logger")
	}
}

func TestAuthFailureRedaction(t *testing.T) {
	var out bytes.Buffer
	w := log.NewEventWriterBase("default", "memory", log.WriterMode{Level: log.ERROR})
	w.OutputWriteCloser = util.NopCloser{Writer: &out}
	stop := log.StartDefault(w)
	defer stop()
	for _, err := range []error{errors.New("private non-DB failure"), &pgconn.PgError{Code: "private\n", Message: "private"}, &pgconn.PgError{Code: "23505", Detail: "private"}} {
		authFailure(httptest.NewRecorder(), "test", err)
	}
	if !stop() {
		t.Fatal("log drain")
	}
	got := out.String()
	if strings.Contains(got, "private") || strings.Count(got, "[E]") != 3 || !strings.Contains(got, "23505") {
		t.Fatal(got)
	}
}
