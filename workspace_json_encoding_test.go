package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/modules/web/routing"
	appctx "github.com/datvtph41107/bescom/services/context"
)

func TestWorkspaceJSONEncodingError(t *testing.T) {
	const fallback = "{\"status\":\"internal_error\"}\n"
	for _, tc := range []struct {
		name, caller      string
		parallel, partial bool
	}{
		{"live", "workspaceTransaction", false, false},
		{"parallel", "getWorkspaceSettingsAPI", true, false},
		{"fallback write fails", "workspaceTransaction", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			writer := log.NewEventWriterBase("encoding", "memory", log.WriterMode{Level: log.INFO})
			writer.OutputWriteCloser = util.NopCloser{Writer: &out}
			stop := log.StartDefault(writer)
			defer stop()
			logs := httpLoggers{router: routing.LogPrinter(log.GetLogger(log.DEFAULT), 0), requests: &routing.LoggerRequestManager{}}
			a := &authService{store: settingsStore{scenario: "invalid deadline"}, timeout: time.Second, frontendURL: "http://localhost", cookieOnly: true}
			next := newRouter(a, http.NotFound)
			if tc.parallel {
				mux := http.NewServeMux()
				mux.Handle("GET /api/v1/me/workspaces/{id}/settings", a.parallelWorkspaceSettings())
				next = captureMatchedRoute(mux)
			}
			rec := httptest.NewRecorder()
			var w http.ResponseWriter = rec
			partial := &partialSettingsWriter{ResponseRecorder: rec}
			if tc.partial {
				w = partial
			}
			req := settingsWriteRequest(t, "http://localhost")
			req.Header.Set("X-Request-ID", "private")
			ingress(config{Environment: "local"}, logs, next).ServeHTTP(w, req)
			if !stop() {
				t.Fatal("log drain")
			}
			assertNoTrackedRequests(t, logs.requests)
			id := rec.Header().Get("X-Request-ID")
			if rec.Code != 500 || len(id) != 32 || rec.Header().Get("Content-Type") != "application/json" || rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("invalid error response")
			}
			got := out.String()
			if strings.Count(got, "JSON encoding failed type=*json.MarshalerError request_id="+id) != 1 ||
				!strings.Contains(got, tc.caller) || strings.Contains(got, "private") || strings.Contains(got, "year outside") {
				t.Fatal(got)
			}
			if tc.partial {
				if partial.calls != 1 || rec.Body.String() != fallback[:7] || !strings.Contains(got, "[E] failed method=GET") ||
					!strings.Contains(got, "status=500 aborted=false write_failed=true") || !strings.Contains(got, "written_bytes=7 request_id="+id) ||
					strings.Count(got, "JSON response write failed") != 1 {
					t.Fatal(got)
				}
			} else {
				if rec.Body.String() != fallback || strings.Contains(got, "write_failed") || strings.Contains(got, "JSON response write failed") {
					t.Fatal(got)
				}
				if tc.parallel {
					// The parallel handler has no FuncInfo.
					if !strings.Contains(got, "[E] router: completed GET /api/v1/me/workspaces/{id}/settings, 500 Internal Server Error in ") ||
						!strings.Contains(got, " @ unknown-handler request_id="+id) {
						t.Fatal(got)
					}
				} else if !strings.Contains(got, "[I] router: completed GET /api/v1/me/workspaces/{id}/settings, 500 Internal Server Error in ") ||
					!strings.Contains(got, "getWorkspaceSettings) request_id="+id) || strings.Count(got, "[E]") != 1 {
					t.Fatal(got)
				}
			}
		})
	}
}

func TestAuthJSONEncodingAfterCommit(t *testing.T) {
	rec := httptest.NewRecorder()
	w := appctx.WrapResponseWriter(rec)
	authJSON(w, http.StatusCreated, map[string]string{"name": "A&B"})
	authJSON(w, http.StatusOK, json.RawMessage("{"))
	if rec.Code != http.StatusCreated || rec.Body.String() != "{\"name\":\"A\\u0026B\"}\n" || w.WriteFailed() {
		t.Fatal("late encoding failure changed the original response")
	}
}
