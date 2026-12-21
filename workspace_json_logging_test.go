package main

import (
	"bytes"
	stdlog "log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/util"
)

// Keep the default and router outputs separate, just as in startHTTPLoggers.
// The application manager and the standard logger are process-wide.
func TestWorkspaceJSONLoggingOwnership(t *testing.T) {
	for _, mode := range []string{"", "console"} {
		t.Run("router="+mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.ini")
			if err := os.WriteFile(path, []byte("[log]\nCOLORIZE=false\nlogger.router.MODE="+mode+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := setting.LoadLogConfig(path, log.INFO)
			if err != nil {
				t.Fatal(err)
			}
			var mainLog, routerLog, standard bytes.Buffer
			defer stdlog.SetOutput(stdlog.Writer())
			stdlog.SetOutput(&standard)
			writer := log.NewEventWriterBase("default", "memory", log.WriterMode{Level: log.ERROR})
			writer.OutputWriteCloser = util.NopCloser{Writer: &mainLog}
			if cfg.Router.Writer != nil {
				cfg.Router.Writer.Base().OutputWriteCloser = util.NopCloser{Writer: &routerLog}
			}
			stop := log.StartDefault(writer)
			defer stop()
			logs := startHTTPLoggers(cfg)
			if (logs.router == nil) != (mode == "") || (logs.requests == nil) != (mode == "") {
				t.Fatal("wrong router configuration")
			}

			type expected struct {
				id, caller    string
				encode, write int
			}
			var requests []expected
			for _, scenario := range []string{"no grant", "invalid deadline"} {
				a := &authService{store: settingsStore{scenario: scenario}, timeout: time.Second, frontendURL: "http://localhost", cookieOnly: true}
				mux := http.NewServeMux()
				mux.Handle("GET /api/v1/me/workspaces/{id}/settings", a.parallelWorkspaceSettings())
				for caller, next := range map[string]http.Handler{
					"workspaceTransaction":    newRouter(a, http.NotFound),
					"getWorkspaceSettingsAPI": captureMatchedRoute(mux),
				} {
					h := ingress(config{Environment: "local"}, logs, next)
					for _, partial := range []bool{false, true} {
						rec := httptest.NewRecorder()
						var w http.ResponseWriter = rec
						if partial {
							w = &partialSettingsWriter{ResponseRecorder: rec}
						}
						req := settingsWriteRequest(t, "http://localhost")
						req.Header.Set("X-Request-ID", "private")
						h.ServeHTTP(w, req)
						id := rec.Header().Get("X-Request-ID")
						if len(id) != 32 {
							t.Fatal("missing server request ID")
						}
						want := expected{id: id, caller: caller}
						if scenario == "invalid deadline" {
							want.encode = 1
						}
						if partial {
							want.write = 1
						}
						requests = append(requests, want)
					}
				}
			}
			if !stop() {
				t.Fatal("log drain")
			}
			if standard.Len() != 0 {
				t.Fatal("JSON errors bypassed the default logger")
			}
			app, router := mainLog.String(), routerLog.String()
			if strings.Contains(app+router, "private") || strings.Contains(router, "JSON ") ||
				strings.Count(app, "\n") != 8 || mode == "" && router != "" {
				t.Fatal("unexpected, duplicate or unsafe JSON log", app, router)
			}
			if mode != "" && (strings.Count(router, "router: ") != len(requests) || strings.Count(router, "[I] router: completed") != len(requests) || strings.Contains(router, "request_id=")) {
				t.Fatal(router)
			}
			for _, want := range requests {
				key := "request_id=" + want.id
				encode, write := 0, 0
				for line := range strings.Lines(app) {
					if !strings.Contains(line, key) {
						continue
					}
					if !strings.Contains(line, want.caller) || !strings.Contains(line, "[E]") {
						t.Fatal(line)
					}
					switch {
					case strings.Contains(line, "JSON encoding failed type="):
						encode++
					case strings.Contains(line, "JSON response write failed type="):
						write++
					default:
						t.Fatal(line)
					}
				}
				if encode != want.encode || write != want.write ||
					strings.Contains(router, want.id) {
					t.Fatalf("caller=%s encode=%d write=%d id=%s\n%s\n%s", want.caller, encode, write, want.id, app, router)
				}
			}
		})
	}
}
