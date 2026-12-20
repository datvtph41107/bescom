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
	"github.com/datvtph41107/bescom/modules/web/routing"
)

func TestRouterHTTP(t *testing.T) {
	for _, level := range []string{"trace", "debug", "warn", "off"} {
		t.Run(level, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.ini")
			cfg := "[log]\nlogger.router.MODE=router\n[log.router]\nMODE=console\nLEVEL=" + level + "\nPREFIX=\"[router] \"\n"
			if level == "off" {
				cfg = "[log]\nlogger.router.MODE=\n"
			}
			if err := os.WriteFile(path, []byte(cfg), 0600); err != nil {
				t.Fatal(err)
			}
			routerCfg, err := setting.LoadLogConfig(path, log.INFO)
			w := routerCfg.Router.Writer
			if err != nil {
				t.Fatal(err)
			}
			d := log.NewEventWriterConsole("default", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
			stop := log.StartDefault(d)
			defer stop()
			var out bytes.Buffer
			var routerLog *log.LoggerImpl
			if w != nil {
				w.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
				routerLog = log.GetLogger("router")
				routerLog.ReplaceAllWriters(w)
			}
			handler := newRouter(&authService{}, http.NotFound)
			server := httptest.NewServer(ingress(config{Environment: "local"}, httpLoggers{router: routing.LogPrinter(routerLog, routerCfg.Router.SlowThreshold)}, handler))
			defer server.Close()
			var ids []string
			for _, tc := range []struct {
				path   string
				status int
				route  string
			}{
				{"/health?token=PRIVATE", 200, "GET /health"},
				{"/unknown/PRIVATE", 404, "unmatched"},
			} {
				resp, err := server.Client().Get(server.URL + tc.path)
				if err != nil {
					t.Fatal(err)
				}
				body, err := io.ReadAll(resp.Body)
				resp.Body.Close()
				if err != nil || resp.StatusCode != tc.status {
					t.Fatal(err, resp.StatusCode)
				}
				id := resp.Header.Get("X-Request-ID")
				if len(id) != 32 {
					t.Fatal("missing request id")
				}
				t.Logf("%s %s id=%s body=%q", tc.route, resp.Status, id, body)
				ids = append(ids, id)
			}
			server.Close()
			if !stop() {
				t.Fatal("drain timeout")
			}
			got := out.String()
			t.Log(got)
			if level == "warn" || level == "off" {
				if got != "" {
					t.Fatal(got)
				}
				return
			}
			for _, id := range ids {
				want := 1
				if level == "trace" {
					want = 2
				}
				if strings.Count(got, "request_id="+id) != want {
					t.Fatal("request id mismatch", got)
				}
			}
			if strings.Contains(got, "PRIVATE") || strings.Contains(got, "token=") || strings.Count(got, "completed ") != 2 || strings.Count(got, "duration=") != 2 || !strings.Contains(got, `route="GET /health" status=200`) || !strings.Contains(got, `route="unmatched" status=404`) {
				t.Fatal(got)
			}
			if (level == "trace" && strings.Count(got, "started ") != 2) || (level != "trace" && strings.Contains(got, "started ")) {
				t.Fatal(got)
			}
		})
	}
}

func TestRouterEndStates(t *testing.T) {
	var out bytes.Buffer
	w := log.NewEventWriterConsole("router", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
	w.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
	logger := log.NewLoggerWithWriters(t.Context(), "router", w)
	defer logger.Close()
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/empty":
			return
		case "/body":
			_, _ = w.Write([]byte("ok"))
		case "/early":
			w.WriteHeader(103)
			w.WriteHeader(204)
		case "/panic":
			panic("PRIVATE")
		case "/abort":
			w.WriteHeader(202)
			panic(http.ErrAbortHandler)
		}
	})
	s := httptest.NewServer(ingress(config{Environment: "local"}, httpLoggers{router: routing.LogPrinter(logger, 0)}, next))
	// One attempt per case: a reused connection may retry GET after a panic.
	s.Client().Transport.(*http.Transport).DisableKeepAlives = true
	defer s.Close()
	for _, tc := range []struct {
		path string
		code int
	}{{"/empty", 200}, {"/body", 200}, {"/early", 204}, {"/panic", 0}, {"/abort", 0}} {
		resp, err := s.Client().Get(s.URL + tc.path)
		if err != nil {
			if tc.code != 0 {
				t.Fatal(err)
			}
			continue
		}
		resp.Body.Close()
		if tc.code == 0 || resp.StatusCode != tc.code {
			t.Fatal(tc.path, resp.Status)
		}
	}
	s.Close()
	logger.Close()
	got := out.String()
	if strings.Contains(got, "PRIVATE") || strings.Count(got, "status=200 aborted=false") != 2 || !strings.Contains(got, "status=204 aborted=false") || strings.Count(got, "[W] failed") != 2 || !strings.Contains(got, "status=0 aborted=true") || !strings.Contains(got, "status=202 aborted=true") {
		t.Fatal(got)
	}
}
