package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/modules/web/routing"
)

// Keep the normal two-second session timeout. Use a one-second threshold
// and a virtual clock to exercise the pre-dispatch window deterministically.
func TestWorkspaceSlowBrowserSession(t *testing.T) {
	for _, tc := range []struct {
		name, selector string
		status         int
	}{{"authorized", "5", 200}, {"wrong selector", "6", 401}, {"deadline", "5", 500}} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var out bytes.Buffer
				writer := log.NewEventWriterConsole("router", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
				writer.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
				logger := log.NewLoggerWithWriters(t.Context(), "router", writer)
				defer logger.Close()
				logs := httpLoggers{router: routing.LogPrinter(logger, time.Second), requests: &routing.LoggerRequestManager{}}
				stop := logs.requests.StartSlowQueryDetector(t.Context(), time.Second, logs.logSlowRequest)
				defer stop()
				store := concurrentSettingsStore{settingsStore: settingsStore{scenario: "no grant"}, entered: make(chan sessionObservation, 2), dispatch: make(chan struct{}), release: make(chan struct{})}
				a := &authService{store: store, timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
				handler := ingress(config{Environment: "local"}, logs, newRouter(a, http.NotFound))
				req := httptest.NewRequest("GET", "/api/v1/me/workspaces/42/settings?token=PRIVATE", nil)
				req.Header.Set(sessionSelectorHeader, tc.selector)
				req.Header.Set("X-Request-ID", "PRIVATE")
				session, browser := strings.Repeat("A", 43), strings.Repeat("B", 42)+"A"
				req.AddCookie(&http.Cookie{Name: "bescom-local-session", Value: session})
				req.AddCookie(&http.Cookie{Name: "bescom-local-context", Value: browser})
				w := httptest.NewRecorder()
				done := make(chan struct{})
				go func() { defer close(done); handler.ServeHTTP(w, req) }()
				before := <-store.entered
				if before.info.FuncInfo != nil || before.info.Pattern != "" || before.info.Operation != "GetBoundBrowserSession" || before.info.Method != "GET" {
					t.Fatal(before)
				}
				time.Sleep(time.Second)
				synctest.Wait()
				assertNoTrackedRequests(t, logs.requests)
				if tc.status != 500 {
					close(store.dispatch)
				}
				if tc.status == 200 {
					inside := <-store.entered
					if inside.id != before.id || inside.info.Operation != "" || inside.info.FuncInfo != routing.GetFuncInfo((*authService).getWorkspaceSettings) {
						t.Fatal(inside)
					}
					close(store.release)
				}
				<-done
				stop()
				logger.Close()
				got := out.String()
				warning, completion, ok := strings.Cut(got, "\n")
				want := "[W] router: slow      GET /api/v1/me/workspaces/42/settings for 192.0.2.1:1234, elapsed 1000.0ms @ unknown-handler operation=GetBoundBrowserSession"
				if !ok || !strings.HasSuffix(warning, want) || strings.Contains(warning, "status=") || strings.Contains(warning, "written_bytes=") || strings.Contains(warning, "getWorkspaceSettings") {
					t.Fatal("invalid warning before dispatch", warning)
				}
				wantCompletion := "[I] router: completed GET /api/v1/me/workspaces/42/settings for 192.0.2.1:1234, 401 Unauthorized in "
				if tc.status == 200 {
					wantCompletion = "[I] router: completed GET /api/v1/me/workspaces/42/settings for 192.0.2.1:1234, 200 OK in 1000.0ms"
				} else if tc.status == 500 {
					wantCompletion = "[E] router: completed GET /api/v1/me/workspaces/42/settings for 192.0.2.1:1234, 500 Internal Server Error in "
					if !strings.Contains(completion, " @ unknown-handler") {
						t.Fatal("missing handler fallback after session timeout", completion)
					}
				}
				if w.Code != tc.status || w.Header().Get("X-Request-ID") != before.id ||
					strings.Contains(got, "request_id=") || strings.Contains(got, before.id) || strings.Contains(completion, "operation=") ||
					!strings.Contains(completion, wantCompletion) || strings.Contains(completion, "getWorkspaceSettings") != (tc.status == 200) {
					t.Fatalf("status=%d logs=%s", w.Code, got)
				}
				for _, s := range []string{"PRIVATE", session, browser, "127.0.0.1", "slow_completed"} {
					if strings.Contains(got, s) {
						t.Fatal("unexpected data in router log")
					}
				}
				assertNoTrackedRequests(t, logs.requests)
			})
		})
	}
}
