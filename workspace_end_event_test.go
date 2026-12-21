package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/modules/web/routing"
)

type endEventStore struct{ settingsStore }

func (s endEventStore) GetSessionUser(ctx context.Context, hash []byte) (db.User, error) {
	switch s.scenario {
	case "panic before write", "recovered panic":
		panic("private panic")
	case "abort":
		panic(http.ErrAbortHandler)
	}
	return s.settingsStore.GetSessionUser(ctx, hash)
}

func TestWorkspaceEndEvent(t *testing.T) {
	for _, tc := range []struct {
		scenario string
		status   int
		aborted  bool
		outcome  string
	}{
		{"no grant", 200, false, "[I] router: completed"},
		{"revoked", 401, false, "[I] router: completed"},
		{"missing", 404, false, "[I] router: completed"},
		{"database failure", 500, false, "[I] router: completed"},
		{"commit failure", 500, false, "[I] router: completed"},
		{"panic before write", 0, true, "[W] router: failed   "},
		{"panic after flush", 200, true, "[W] router: failed   "},
		{"abort", 0, true, "[W] router: failed   "},
		{"recovered panic", 500, false, "[W] router: failed   "},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			var router, access bytes.Buffer
			capture := func(name string, level log.Level, buf *bytes.Buffer) *log.LoggerImpl {
				w := log.NewEventWriterConsole(name, log.WriterMode{Level: level, WriterOption: log.WriterConsoleOption{Stderr: true}})
				w.Base().OutputWriteCloser = util.NopCloser{Writer: buf}
				l := log.NewLoggerWithWriters(t.Context(), name, w)
				t.Cleanup(l.Close)
				return l
			}
			logger := capture("router", log.INFO, &router)
			logs := httpLoggers{router: routing.LogPrinter(logger, 0), access: capture("access", log.INFO, &access), requests: &routing.LoggerRequestManager{}}
			a := &authService{store: endEventStore{settingsStore{scenario: tc.scenario}}, timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
			next := newRouter(a, http.NotFound)
			switch tc.scenario {
			case "recovered panic":
				// Only the parallel pipeline runs common.RequestContextHandler.
				mux := http.NewServeMux()
				mux.Handle("GET /api/v1/me/workspaces/{id}/settings", a.parallelWorkspaceSettings())
				next = captureMatchedRoute(mux)
			case "panic after flush":
				live := next
				next = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					live.ServeHTTP(w, r)
					if err := http.NewResponseController(w).Flush(); err != nil {
						t.Error(err)
					}
					panic("private panic")
				})
			}
			srv := httptest.NewServer(ingress(config{Environment: "local"}, logs, next))
			defer srv.Close()
			req, err := http.NewRequest("GET", srv.URL+"/api/v1/me/workspaces/42/settings?token=private", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set(sessionSelectorHeader, "5")
			req.AddCookie(&http.Cookie{Name: "bescom-local-session", Value: strings.Repeat("A", 43)})
			req.AddCookie(&http.Cookie{Name: "bescom-local-context", Value: strings.Repeat("B", 42) + "A"})
			resp, err := srv.Client().Do(req)
			var id string
			if tc.status == 0 {
				if err == nil {
					resp.Body.Close()
					t.Fatal("expected connection abort before headers")
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				body, readErr := io.ReadAll(resp.Body)
				resp.Body.Close()
				id = resp.Header.Get("X-Request-ID")
				if resp.StatusCode != tc.status || len(id) != 32 {
					t.Fatalf("unexpected HTTP response %d", resp.StatusCode)
				}
				if tc.aborted {
					if !errors.Is(readErr, io.ErrUnexpectedEOF) {
						t.Fatalf("expected interrupted HTTP/1.1 body, got %v", readErr)
					}
				} else if readErr != nil {
					t.Fatal(readErr)
				}
				if tc.status == 500 {
					want := "{\"status\":\"internal_error\"}\n"
					if tc.scenario == "recovered panic" {
						want = "Internal Server Error\n"
					}
					if string(body) != want {
						t.Fatal("error response changed")
					}
				}
			}
			srv.Close()
			logger.Close()
			logs.access.Close()
			assertNoTrackedRequests(t, logs.requests)
			if id == "" {
				_, suffix, ok := strings.Cut(access.String(), "request_id=")
				id = strings.TrimSpace(suffix)
				if !ok || len(id) != 32 {
					t.Fatal("aborted request missing server ID")
				}
			}
			want := fmt.Sprintf("status=%d aborted=%t ", tc.status, tc.aborted)
			line := router.String()
			if !strings.Contains(line, tc.outcome+" GET /api/v1/me/workspaces/42/settings for 127.0.0.1:") || !strings.Contains(access.String(), want) || strings.Count(access.String(), "request_id="+id) != 1 || strings.Contains(access.String(), "/42/") || strings.Contains(line, "request_id=") || strings.Contains(line+access.String(), "private") {
				t.Fatal(line, access.String())
			}
			if strings.Contains(tc.outcome, "failed") {
				reason := "recovered"
				if tc.aborted {
					reason = "aborted"
				}
				if strings.Count(line, "router: ") != 1 || !strings.Contains(line, ", panic in ") ||
					!strings.HasSuffix(line, ", err="+reason+"\n") || strings.Contains(line, "status=") ||
					strings.Contains(line, "write_failed=") || strings.Contains(line, "written_bytes=") {
					t.Fatal(line)
				}
			} else if !strings.Contains(line, fmt.Sprintf(", %d %s in ", tc.status, http.StatusText(tc.status))) {
				t.Fatal(line)
			}
		})
	}
}
