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
)

func TestRouterOutcome(t *testing.T) {
	const limit = 3 * time.Second
	for _, tc := range []struct {
		elapsed, threshold time.Duration
		aborted, reported  bool
		level              log.Level
		action             string
	}{
		{limit - time.Nanosecond, limit, false, false, log.INFO, "completed"},
		{limit, limit, false, false, log.WARN, "slow_completed"},
		{limit + time.Nanosecond, limit, false, false, log.WARN, "slow_completed"},
		{limit, 0, false, false, log.INFO, "completed"},
		{limit, limit, true, false, log.WARN, "failed"},
		{limit, limit, false, true, log.INFO, "completed"},
		{limit, limit, true, true, log.WARN, "failed"},
	} {
		level, action := routerOutcome(tc.aborted, tc.reported, tc.elapsed, tc.threshold)
		if level != tc.level || action != tc.action {
			t.Errorf("%+v: %v %s", tc, level, action)
		}
	}
}

func TestRouterThresholdHTTP(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.ini")
	if err := os.WriteFile(path, []byte("[log]\nlogger.router.MODE=router\n[log.router]\nMODE=console\nLEVEL=info\nSLOW_THRESHOLD=250ms\n"), 0600); err != nil {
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
	srv := httptest.NewServer(ingress(config{Environment: "local", RouterSlowThreshold: rc.Router.SlowThreshold}, httpLoggers{router: logger}, captureMatchedRoute(mux)))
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
	for _, want := range []string{`[I] completed method=GET route="GET /health" status=200`, `[W] slow_completed method=GET route="GET /slow" status=200`, `[W] failed method=GET route="GET /panic" status=0 aborted=true`} {
		if strings.Count(got, want) != 1 {
			t.Error(want)
		}
	}
	if strings.Contains(got, "private-marker") || strings.Count(got, "duration=") != 3 {
		t.Fatal(got)
	}
}
