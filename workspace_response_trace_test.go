package main

import (
	"bytes"
	"fmt"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/modules/web/routing"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/httplib"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/routers/common"
	web "github.com/datvtph41107/bescom/services/context"
)

// Compare the instrumented chain with the actual Workspace Settings handler.
func TestWorkspaceResponseTrace(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      int
		entersAPI bool
	}{
		{"no grant", 200, true}, {"no credentials", 401, true}, {"non-member", 404, true}, {"foreign origin", 403, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &authService{store: settingsStore{scenario: tc.name}, timeout: time.Second, frontendURL: "http://localhost", cookieOnly: true}
			const pattern = "GET /api/v1/me/workspaces/{id}/settings"
			var reference string
			for _, probe := range []bool{true, false} {
				observed := make(chan int, 1)
				mux := http.NewServeMux()
				// Build the instrumented chain per request so no pointer is shared across requests.
				original := a.parallelWorkspaceSettings()
				mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
					outer, ok := w.(*web.Response)
					if !ok {
						t.Errorf("expected LOG-03.02 writer, got %T", w)
						return
					}
					defer func() { observed <- outer.WrittenSize() }()
					if !probe {
						original.ServeHTTP(w, r)
						return
					}
					t.Logf("ingress -> mux: w=%p req=%p id=%s", outer, r, r.PathValue("id"))
					entered, cleaned := false, false
					var bound *http.Request
					endpoint := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						api := web.GetAPIContext(r)
						entered = true
						t.Logf("endpoint: w=%p Base.Resp=%p req=%p api=%p Base=%p", w, api.Resp, r, api, api.Base)
						if w != outer || api.Resp != outer || api.Req != r || r != bound || api.Written() || api.GetContextValue(web.BaseContextKey) != api.Base || web.GetAPIContext(r) != api {
							t.Error("identity or initial state mismatch")
						}
						a.getWorkspaceSettingsAPI(api)
						t.Logf("return: status=%d written_bytes=%d", api.WrittenStatus(), api.Resp.WrittenSize())
						if !api.Written() || api.WrittenStatus() != tc.code {
							t.Error("missing status")
						}
					})
					apiHandler := web.APIContexter()(endpoint)
					afterCommon := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						bound = r
						rc := reqctx.FromContext(r.Context())
						t.Logf("after common: w=%p req=%p rc=%p", w, r, rc)
						if w != outer || rc == nil || httplib.RequestFromContext(rc) != r || rc.GetContextValue(web.BaseContextKey) != nil {
							t.Error("request binding mismatch")
							return
						}
						rc.AddCleanUp(func() { cleaned = true })
						apiHandler.ServeHTTP(w, r)
					})
					a.sessionTransport(common.RequestContextHandler()(afterCommon)).ServeHTTP(w, r)
					if entered != tc.entersAPI || cleaned != entered || outer.WrittenStatus() != tc.code || outer.WrittenSize() == 0 {
						t.Errorf("entered=%t cleaned=%t status=%d", entered, cleaned, outer.WrittenStatus())
					}
					t.Logf("outer: w=%p entered=%t cleaned=%t status=%d bytes=%d", outer, entered, cleaned, outer.WrittenStatus(), outer.WrittenSize())
				})
				var out, accesses bytes.Buffer
				w := log.NewEventWriterConsole("router", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
				w.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
				logger := log.NewLoggerWithWriters(t.Context(), "router", w)
				defer logger.Close()
				aw := log.NewEventWriterConsole("access", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
				aw.Base().OutputWriteCloser = util.NopCloser{Writer: &accesses}
				access := log.NewLoggerWithWriters(t.Context(), "access", aw)
				defer access.Close()
				srv := httptest.NewServer(ingress(config{Environment: "local"}, httpLoggers{router: routing.LogPrinter(logger, 0), access: access}, captureMatchedRoute(mux)))
				req, err := http.NewRequest("GET", srv.URL+"/api/v1/me/workspaces/42/settings", nil)
				if err != nil {
					t.Fatal(err)
				}
				if tc.name != "no credentials" {
					req.Header.Set(sessionSelectorHeader, "5")
					req.AddCookie(&http.Cookie{Name: "bescom-local-session", Value: strings.Repeat("A", 43)})
					req.AddCookie(&http.Cookie{Name: "bescom-local-context", Value: strings.Repeat("B", 42) + "A"})
				}
				if tc.name == "foreign origin" {
					req.Header.Set("Origin", "https://other.invalid")
				}
				resp, err := srv.Client().Do(req)
				if err != nil {
					srv.Close()
					t.Fatal(err)
				}
				body, err := io.ReadAll(resp.Body)
				resp.Body.Close()
				srv.Close()
				if err != nil || resp.StatusCode != tc.code || resp.Header.Get("Cache-Control") != "no-store" {
					t.Fatal(err, resp.Status)
				}
				logger.Close()
				access.Close()
				id := resp.Header.Get("X-Request-ID")
				record := out.String()
				accessLine := accesses.String()
				if len(id) != 32 || strings.Count(accessLine, "request_id="+id) != 1 || strings.Contains(accessLine, "/42/") || !strings.Contains(accessLine, fmt.Sprintf("route=%q status=%d ", pattern, tc.code)) || !strings.Contains(accessLine, fmt.Sprintf("written_bytes=%d ", len(body))) {
					t.Fatal(accessLine)
				}
				// The probe calls Settings without binding FuncInfo. Origin
				// rejection stops before the binding on both paths.
				known := !probe && tc.entersAPI
				level := "[I]"
				if !known && tc.code != http.StatusOK {
					level = "[E]"
				}
				if strings.Contains(record, "request_id=") || !strings.Contains(record, level+" router: completed GET /api/v1/me/workspaces/42/settings for 127.0.0.1:") || !strings.Contains(record, fmt.Sprintf(", %d %s in ", tc.code, http.StatusText(tc.code))) {
					t.Fatal(record)
				}
				if strings.Contains(record+accessLine, strings.Repeat("A", 43)) || strings.Contains(record+accessLine, strings.Repeat("B", 42)) {
					t.Fatal("unexpected credentials")
				}
				if strings.Count(record, "router: completed") != 1 || strings.Contains(record, "getWorkspaceSettingsAPI)") != known || strings.Contains(record, " @ unknown-handler") == known {
					t.Fatal(record)
				}
				select {
				case n := <-observed:
					if n != len(body) {
						t.Fatalf("written=%d client=%d", n, len(body))
					}
				default:
					t.Fatal("no response observation")
				}
				if probe {
					reference = string(body)
				} else if reference != string(body) {
					t.Fatal("probe changed the body")
				}
				t.Logf("probe=%t client=%d body=%s", probe, resp.StatusCode, strings.TrimSpace(string(body)))
			}
		})
	}
}
