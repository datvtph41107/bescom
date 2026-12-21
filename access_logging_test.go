package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/util"
)

func TestAccessHTTP(t *testing.T) {
	for _, router := range []string{"", "router"} {
		t.Run("router="+router, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.ini")
			ini := "[log]\nCOLORIZE=false\nlogger.access.MODE=console\nlogger.router.MODE=" + router + "\n[log.router]\nMODE=console\nLEVEL=warn\n"
			if err := os.WriteFile(path, []byte(ini), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := setting.LoadLogConfig(path, log.ERROR)
			if err != nil || cfg.Access == nil {
				t.Fatal("access unavailable", err)
			}
			var access, routes bytes.Buffer
			cfg.Access.Base().OutputWriteCloser = util.NopCloser{Writer: &access}
			if cfg.Router.Writer != nil {
				cfg.Router.Writer.Base().OutputWriteCloser = util.NopCloser{Writer: &routes}
			}
			stop := log.StartDefault(log.NewEventWriterConsole("default", log.WriterMode{Level: log.ERROR, WriterOption: log.WriterConsoleOption{Stderr: true}}))
			defer stop()
			logs := startHTTPLoggers(cfg)
			mux := http.NewServeMux()
			mux.HandleFunc("GET /workspaces/{id}", func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "PRIVATE") })
			mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) { panic("PRIVATE") })
			srv := httptest.NewServer(ingress(config{Environment: "local"}, logs, captureMatchedRoute(mux)))
			// One attempt per case: a reused connection may retry GET after a panic.
			srv.Client().Transport.(*http.Transport).DisableKeepAlives = true
			defer srv.Close()
			var ids []string
			for _, tc := range []struct {
				path   string
				status int
			}{{"/workspaces/PRIVATE?key=PRIVATE", 200}, {"/PRIVATE", 404}, {"/panic", 0}} {
				req, err := http.NewRequest("GET", srv.URL+tc.path, nil)
				if err != nil {
					t.Fatal(err)
				}
				for _, key := range []string{"X-Request-ID", "Cookie", "Referer", "User-Agent", "Authorization"} {
					req.Header.Set(key, "PRIVATE")
				}
				resp, err := srv.Client().Do(req)
				if tc.status == 0 && err != nil {
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				resp.Body.Close()
				if resp.StatusCode != tc.status {
					t.Fatal(resp.Status)
				}
				ids = append(ids, resp.Header.Get("X-Request-ID"))
			}
			srv.Close()
			if !stop() {
				t.Fatal("drain timeout")
			}
			got := access.String()
			if strings.Contains(got, "PRIVATE") || strings.Contains(got, "127.0.0.1") || strings.Count(got, "[access] ") != 3 || strings.Count(got, "duration_us=") != 3 {
				t.Fatal(got)
			}
			for _, want := range []string{`route="GET /workspaces/{id}" status=200 aborted=false written_bytes=7`, `route="unmatched" status=404 aborted=false`, `route="GET /panic" status=0 aborted=true`} {
				if strings.Count(got, want) != 1 {
					t.Fatal(got)
				}
			}
			for _, id := range ids {
				if len(id) != 32 || strings.Count(got, "request_id="+id) != 1 {
					t.Fatal(got)
				}
			}
			if router == "" && routes.Len() != 0 || router != "" && (strings.Count(routes.String(), "\n") != 3 ||
				strings.Count(routes.String(), "[E] router: completed GET /workspaces/{id} ") != 1 ||
				strings.Count(routes.String(), "router: failed ") != 1 || strings.Count(routes.String(), "[E] router: completed GET unmatched ") != 1 ||
				!strings.Contains(routes.String(), ", 404 Not Found in ") || strings.Contains(routes.String(), "PRIVATE")) {
				t.Fatal(routes.String())
			}
			t.Log(got)
		})
	}
}
