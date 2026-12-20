package main

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/modules/web/routing"
)

type partialSettingsWriter struct {
	*httptest.ResponseRecorder
	calls int
}

func (w *partialSettingsWriter) Write(p []byte) (int, error) {
	w.calls++
	n, _ := w.ResponseRecorder.Write(p[:min(len(p), 7)])
	return n, errors.New("private write error")
}

func settingsWriteRequest(t *testing.T, base string) *http.Request {
	t.Helper()
	req, err := http.NewRequest("GET", base+"/api/v1/me/workspaces/42/settings?token=private", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(sessionSelectorHeader, "5")
	req.AddCookie(&http.Cookie{Name: "bescom-local-session", Value: strings.Repeat("A", 43)})
	req.AddCookie(&http.Cookie{Name: "bescom-local-context", Value: strings.Repeat("B", 42) + "A"})
	return req
}

func TestWorkspacePartialWrite(t *testing.T) {
	for _, tc := range []struct {
		scenario string
		status   int
		level    string
	}{
		{"no grant", 200, "[W]"},
		{"parallel", 200, "[W]"},
		{"database failure", 500, "[E]"},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			var out bytes.Buffer
			writer := log.NewEventWriterConsole("router", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
			writer.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
			logger := log.NewLoggerWithWriters(t.Context(), "router", writer)
			defer logger.Close()
			logs := httpLoggers{router: routing.LogPrinter(logger, 0), requests: &routing.LoggerRequestManager{}}
			a := &authService{store: settingsStore{scenario: tc.scenario}, timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
			next := newRouter(a, http.NotFound)
			if tc.scenario == "parallel" {
				mux := http.NewServeMux()
				mux.Handle("GET /api/v1/me/workspaces/{id}/settings", a.parallelWorkspaceSettings())
				next = captureMatchedRoute(mux)
			}
			w := &partialSettingsWriter{ResponseRecorder: httptest.NewRecorder()}
			ingress(config{Environment: "local"}, logs, next).ServeHTTP(w, settingsWriteRequest(t, "http://localhost"))
			logger.Close()
			assertNoTrackedRequests(t, logs.requests)
			id := w.Header().Get("X-Request-ID")
			if w.calls != 1 || w.Code != tc.status || w.Body.Len() != 7 || len(id) != 32 {
				t.Fatalf("writes=%d status=%d bytes=%d", w.calls, w.Code, w.Body.Len())
			}
			line := out.String()
			want := fmt.Sprintf("status=%d aborted=false write_failed=true ", tc.status)
			if strings.Contains(line, "request_id=") || !strings.Contains(line, tc.level+" router: failed    GET ") ||
				!strings.Contains(line, want) || !strings.Contains(line, "written_bytes=7 in ") ||
				strings.Contains(line, "private") || !strings.Contains(line, "/42/settings for unknown, ") {
				t.Fatal(line)
			}
		})
	}
}

// A small Settings response can fit in net/http's buffer. Reset the TCP
// connection after Write, then force a flush only in this test.
func TestWorkspaceClientDisconnect(t *testing.T) {
	a := &authService{store: settingsStore{scenario: "no grant"}, timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	live := newRouter(a, http.NotFound)
	ready := make(chan struct{})
	end := make(chan routing.RequestLog, 1)
	logs := httpLoggers{requests: &routing.LoggerRequestManager{}, router: func(event routing.Event, info routing.RequestLog) {
		if event == routing.EndEvent {
			end <- info
		}
	}}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		live.ServeHTTP(w, r)
		close(ready)
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
			t.Error("client reset did not cancel request")
			return
		}
		if err := http.NewResponseController(w).Flush(); err == nil {
			t.Error("expected flush error after reset")
		}
	})
	srv := httptest.NewServer(ingress(config{Environment: "local"}, logs, next))
	defer srv.Close()
	conn, err := net.DialTimeout("tcp", srv.Listener.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = conn.(*net.TCPConn).SetLinger(0); err != nil {
		t.Fatal(err)
	}
	if err = settingsWriteRequest(t, srv.URL).Write(conn); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ready:
		conn.Close()
	case <-time.After(5 * time.Second):
		t.Fatal("Settings did not return")
	}
	select {
	case info := <-end:
		if info.Status != 200 || info.Aborted || !info.WriteFailed || info.WrittenBytes == 0 {
			t.Fatalf("unexpected EndEvent %+v", info)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("missing EndEvent")
	}
	assertNoTrackedRequests(t, logs.requests)
}
