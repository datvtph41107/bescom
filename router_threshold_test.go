package main

import (
	"bytes"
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
	"github.com/datvtph41107/bescom/modules/web/routing"
)

func TestRouterThresholdHTTP(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.ini")
	if err := os.WriteFile(path, []byte("[log]\nCOLORIZE=false\nlogger.router.MODE=router\n[log.router]\nMODE=console\nLEVEL=info\nSLOW_THRESHOLD=250ms\n"), 0600); err != nil {
		t.Fatal(err)
	}
	rc, err := setting.LoadLogConfig(path, log.INFO)
	if err != nil || rc.Router.Writer == nil || rc.Router.SlowThreshold != 250*time.Millisecond {
		t.Fatal(rc, err)
	}
	var out bytes.Buffer
	rc.Router.Writer.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
	logger := log.NewLoggerWithWriters(t.Context(), "router", rc.Router.Writer)
	defer logger.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		writeStatus(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		panic("private-marker")
	})
	// These routes lack FuncInfo. Without a detector, duration alone must
	// neither synthesize a warning nor turn a panic into a completion.
	srv := httptest.NewServer(ingress(config{Environment: "local"}, httpLoggers{router: routing.LogPrinter(logger)}, captureMatchedRoute(mux)))
	// One attempt per case: a reused connection may retry GET after a panic.
	srv.Client().Transport.(*http.Transport).DisableKeepAlives = true
	defer srv.Close()
	for _, path := range []string{"/health", "/slow", "/panic"} {
		resp, err := srv.Client().Get(srv.URL + path)
		if err != nil {
			if path != "/panic" {
				t.Fatal(err)
			}
			continue
		}
		resp.Body.Close()
		if resp.StatusCode != 200 || path == "/panic" {
			t.Fatal(path, resp.Status)
		}
	}
	srv.Close()
	logger.Close()
	got := out.String()
	t.Log(got)
	for _, want := range []string{
		"[E] router: completed GET /health for 127.0.0.1:",
		"[E] router: completed GET /slow for 127.0.0.1:",
		"[W] router: failed    GET /panic for 127.0.0.1:",
		", panic in ",
	} {
		if strings.Count(got, want) != 1 {
			t.Error(want)
		}
	}
	if strings.Contains(got, "private-marker") || strings.Count(got, "ms @ ") != 3 || strings.Count(got, ", 200 OK in ") != 2 {
		t.Fatal(got)
	}
}
