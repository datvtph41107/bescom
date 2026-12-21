package api

import (
	"bytes"
	"context"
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
)

// The cause must survive filtering the HTTP completion or disabling SQL logs.
func TestWorkspaceCompleted500Postgres(t *testing.T) {
	for _, tc := range []struct {
		name     string
		router   log.Level
		database bool
	}{
		{"router info", log.INFO, false},
		{"router info and db", log.INFO, true},
		{"router error", log.ERROR, false},
		{"router error and db", log.ERROR, true},
		{"router disabled", log.UNDEFINED, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			var app, router, sql bytes.Buffer
			capture := func(name string, level log.Level, out *bytes.Buffer) log.EventWriter {
				w := log.NewEventWriterBase(name, "memory", log.WriterMode{Level: level})
				w.OutputWriteCloser = util.NopCloser{Writer: out}
				return w
			}
			stop := log.StartDefault(capture("default", log.ERROR, &app))
			defer stop()
			var cfg setting.LogConfig
			if tc.router != log.UNDEFINED {
				cfg.Router.Writer = capture("router", tc.router, &router)
			}
			if tc.database {
				cfg.Database.Writer = capture("db", log.WARN, &sql)
			}
			logs := StartHTTPLoggers(cfg)
			server, pool := settingsTestPool(t, ctx, database.StartLogger(cfg.Database))
			if _, err := pool.Exec(ctx, "ALTER TABLE pg_temp.workspaces RENAME COLUMN logo_color TO private_marker"); err != nil {
				t.Fatal(err)
			}
			a := &authService{store: db.NewStore(pool), timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
			w := httptest.NewRecorder()
			req := settingsWriteRequest(t, "http://localhost").WithContext(ctx)
			ingress(server, logs, newRouter(a, http.NotFound)).ServeHTTP(w, req)
			pool.Close()
			if !stop() {
				t.Fatal("drain timeout")
			}
			id := w.Header().Get("X-Request-ID")
			if len(id) != 32 || w.Code != 500 || w.Body.String() != "{\"status\":\"internal_error\"}\n" {
				t.Fatal("unexpected HTTP response")
			}
			if strings.Count(app.String(), "[E] auth request_id="+id+` operation="workspace_settings_read"`) != 1 || strings.Count(app.String(), "SQLSTATE 42703") != 1 {
				t.Fatal("missing or duplicate application cause")
			}
			if tc.router == log.INFO {
				if !strings.Contains(router.String(), "[I] router: completed GET /api/v1/me/workspaces/42/settings for unknown, 500 Internal Server Error in ") || !strings.Contains(router.String(), "getWorkspaceSettings)\n") {
					t.Fatal("expected one INFO completion for the handler")
				}
			} else if router.Len() != 0 {
				t.Fatal("filtered router still emitted a record")
			}
			if strings.Contains(router.String(), "request_id=") || strings.Contains(router.String(), "private") || strings.Count(router.String(), "\n") > 1 {
				t.Fatal(router.String())
			}
			if tc.database {
				if !strings.Contains(sql.String(), "[E] operation=GetWorkspaceView outcome=failed") {
					t.Fatal("missing query failure")
				}
			} else if sql.Len() != 0 {
				t.Fatal("unexpected query record")
			}
			for _, out := range []*bytes.Buffer{&app, &sql} {
				if out.Len() == 0 {
					continue
				}
				if strings.Count(out.String(), "\n") != 1 || strings.Count(out.String(), "request_id="+id) != 1 {
					t.Fatal("duplicate or unrelated record")
				}
				for _, s := range []string{"logo_color", "private", "SELECT ", "/42/"} {
					if strings.Contains(out.String(), s) {
						t.Fatalf("unsafe log field %q", s)
					}
				}
			}
		})
	}
}
