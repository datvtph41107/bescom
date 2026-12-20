package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/modules/web/routing"
)

// Both Settings handlers call sessionTx after entry. Probe its first query
// independently of the route pattern and of FuncInfo registration.
type settingsEntryProbe struct {
	failedSettingsStore
	sessionReads int
}

func (s *settingsEntryProbe) GetSessionUser(ctx context.Context, hash []byte) (db.User, error) {
	s.sessionReads++
	return s.failedSettingsStore.GetSessionUser(ctx, hash)
}

func TestWorkspaceUnknownHandler500(t *testing.T) {
	const path = "/api/v1/me/workspaces/{id}/settings"
	for _, tc := range []struct {
		name, scenario, operation, route string
		parallel                         bool
		reads                            int
	}{
		{"session before mux", "deadline", "resolve browser session", "unmatched", false, 0},
		{"direct handler", "database failure", "workspace_settings_read", path, false, 1},
		{"session inside mux", "deadline", "resolve browser session", path, true, 0},
		{"parallel handler", "database failure", "workspace_settings_read", path, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var app, router bytes.Buffer
			capture := func(name string, level log.Level, buf *bytes.Buffer) log.EventWriter {
				w := log.NewEventWriterBase(name, "memory", log.WriterMode{Level: level})
				w.OutputWriteCloser = util.NopCloser{Writer: buf}
				return w
			}
			stop := log.StartDefault(capture("default", log.ERROR, &app))
			defer stop()
			logger := log.GetLogger("router")
			logger.ReplaceAllWriters(capture("router", log.INFO, &router))
			logs := httpLoggers{router: routing.LogPrinter(logger, 0)}
			store := &settingsEntryProbe{failedSettingsStore: failedSettingsStore{settingsStore{scenario: tc.scenario}}}
			a := &authService{store: store, timeout: time.Second, frontendURL: "http://localhost", cookieOnly: true}
			mux := http.NewServeMux()
			var next http.Handler
			if tc.parallel {
				mux.Handle("GET "+path, a.parallelWorkspaceSettings())
				next = captureMatchedRoute(mux)
			} else {
				// Same endpoint without the live router's bindAuthHandler adapter.
				mux.HandleFunc("GET "+path, a.getWorkspaceSettings)
				next = a.sessionTransport(captureMatchedRoute(mux))
			}
			w := httptest.NewRecorder()
			ingress(config{Environment: "local"}, logs, next).ServeHTTP(w, settingsWriteRequest(t, "http://localhost"))
			if !stop() {
				t.Fatal("drain timeout")
			}
			id := w.Header().Get("X-Request-ID")
			if len(id) != 32 || w.Code != 500 || w.Body.String() != "{\"status\":\"internal_error\"}\n" || store.sessionReads != tc.reads {
				t.Fatalf("status=%d session reads=%d", w.Code, store.sessionReads)
			}
			if strings.Count(app.String(), "[E] auth request_id="+id+" operation=\""+tc.operation+"\"") != 1 {
				t.Fatal("missing application operation")
			}
			line := router.String()
			level, handler := "[E]", "unknown-handler"
			if tc.parallel && tc.reads == 1 {
				level, handler = "[I]", routing.GetFuncInfo((*authService).getWorkspaceSettingsAPI).String()
			}
			if strings.Count(line, "\n") != 1 || !strings.Contains(line, level+" router: completed GET "+tc.route+", 500 Internal Server Error in ") || !strings.HasSuffix(line, "ms @ "+handler+" request_id="+id+"\n") {
				t.Fatal("unexpected router completion", line)
			}
			for _, s := range []string{"private", "/42/", "getWorkspaceSettings-fm", "127.0.0.1", "bescom-local-session"} {
				if strings.Contains(line, s) {
					t.Fatal("unexpected request or handler data")
				}
			}
		})
	}
}
