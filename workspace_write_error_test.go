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

func settingsWriteLogs(t *testing.T, out *bytes.Buffer, end chan<- routing.RequestLog) httpLoggers {
	t.Helper()
	writer := log.NewEventWriterConsole("router", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
	writer.Base().OutputWriteCloser = util.NopCloser{Writer: out}
	logger := log.NewLoggerWithWriters(t.Context(), "router", writer)
	t.Cleanup(logger.Close)
	printEvent := routing.LogPrinter(logger, 0)
	return httpLoggers{requests: &routing.LoggerRequestManager{}, router: func(event routing.Event, info routing.RequestLog) {
		printEvent(event, info)
		if event == routing.EndEvent {
			logger.Close()
			end <- info
		}
	}}
}

func TestWorkspacePartialWrite(t *testing.T) {
	for _, tc := range []struct {
		scenario string
		status   int
	}{
		{"no grant", 200},
		{"parallel", 200},
		{"database failure", 500},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			var out bytes.Buffer
			events := make(chan routing.RequestLog, 2)
			logs := settingsWriteLogs(t, &out, events)
			a := &authService{store: settingsStore{scenario: tc.scenario}, timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
			next := newRouter(a, http.NotFound)
			if tc.scenario == "parallel" {
				mux := http.NewServeMux()
				mux.Handle("GET /api/v1/me/workspaces/{id}/settings", a.parallelWorkspaceSettings())
				next = captureMatchedRoute(mux)
			}
			w := &partialSettingsWriter{ResponseRecorder: httptest.NewRecorder()}
			ingress(config{Environment: "local"}, logs, next).ServeHTTP(w, settingsWriteRequest(t, "http://localhost"))
			if len(events) != 1 {
				t.Fatalf("got %d EndEvents", len(events))
			}
			end := <-events
			assertNoTrackedRequests(t, logs.requests)
			id := w.Header().Get("X-Request-ID")
			if w.calls != 1 || w.Code != tc.status || w.Body.Len() != 7 || len(id) != 32 {
				t.Fatalf("writes=%d status=%d bytes=%d", w.calls, w.Code, w.Body.Len())
			}
			line := out.String()
			if end.ID != id || end.Aborted || end.RecoveredPanic || !end.WriteFailed || end.WrittenBytes != 7 || end.Status != tc.status {
				t.Fatalf("unexpected EndEvent %+v", end)
			}
			want := fmt.Sprintf("[I] router: completed GET /api/v1/me/workspaces/42/settings for unknown, %d %s in ", tc.status, http.StatusText(tc.status))
			if strings.Count(line, "router: ") != 1 || !strings.Contains(line, want) ||
				strings.Contains(line, "request_id=") || strings.Contains(line, "private") {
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
	var out bytes.Buffer
	logs := settingsWriteLogs(t, &out, end)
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
		if line := out.String(); !strings.Contains(line, "[I] router: completed GET /api/v1/me/workspaces/42/settings ") ||
			!strings.Contains(line, ", 200 OK in ") || strings.Contains(line, "failed") {
			t.Fatal(line)
		}
		if info.Status != 200 || info.Aborted || info.RecoveredPanic || !info.WriteFailed || info.WrittenBytes == 0 {
			t.Fatalf("unexpected EndEvent %+v", info)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("missing EndEvent")
	}
	assertNoTrackedRequests(t, logs.requests)
}
