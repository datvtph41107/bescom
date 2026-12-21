package api

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/db"
	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/util"
)

type blockedDBOutput struct {
	release chan struct{}
	buf     bytes.Buffer
}

func (s *blockedDBOutput) Write(p []byte) (int, error) {
	// Ignore setup queries. The first request's DEBUG stays inside Write.
	if bytes.Contains(p, []byte("request_id=-")) {
		return len(p), nil
	}
	<-s.release
	return s.buf.Write(p)
}

// Keep the DB writer blocked until both healthy and failing requests finish.
func TestWorkspaceQueueOverflowPostgres(t *testing.T) {
	testWorkspaceQueue(t, false)
}

func TestWorkspaceDrainTimeoutPostgres(t *testing.T) {
	testWorkspaceQueue(t, true)
}

func testWorkspaceQueue(t *testing.T, holdThroughShutdown bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	var app bytes.Buffer
	mainWriter := log.NewEventWriterBase("default", "memory", log.WriterMode{Level: log.ERROR})
	mainWriter.OutputWriteCloser = util.NopCloser{Writer: &app}
	stop := log.StartDefault(mainWriter)
	defer stop()
	dst := &blockedDBOutput{release: make(chan struct{})}
	unblock := sync.OnceFunc(func() { close(dst.release) })
	defer unblock()
	path := filepath.Join(t.TempDir(), "app.ini")
	if err := os.WriteFile(path, []byte("[log]\nlogger.db.MODE=console\n[log.db]\nLEVEL=debug\nSLOW_THRESHOLD=0s\n"), 0600); err != nil {
		t.Fatal(err)
	}
	logs, err := setting.LoadLogConfig(path, log.ERROR)
	if err != nil || logs.Database.Writer == nil {
		t.Fatal("missing DB logger", err)
	}
	w := logs.Database.Writer.Base()
	w.OutputWriteCloser = util.NopCloser{Writer: dst}
	cfg, pool := settingsTestPool(t, ctx, database.StartLogger(logs.Database))
	a := &authService{store: db.NewStore(pool), timeout: 10 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	handler := ingress(cfg, HTTPLoggers{}, newRouter(a, http.NotFound))
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 100 {
		req := settingsWriteRequest(t, "http://localhost").WithContext(ctx)
		wg.Go(func() {
			<-start
			r := httptest.NewRecorder()
			handler.ServeHTTP(r, req)
			if r.Code != http.StatusOK {
				t.Errorf("status %d", r.Code)
			}
		})
	}
	close(start)
	wg.Wait()
	if w.Dropped() == 0 || len(w.Queue) != w.Mode.BufferLen {
		t.Fatal("DEBUG did not exhaust its budget")
	}
	if _, err := pool.Exec(ctx, "ALTER TABLE pg_temp.workspaces RENAME COLUMN logo_color TO omitted"); err != nil {
		t.Fatal(err)
	}
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, settingsWriteRequest(t, "http://localhost").WithContext(ctx))
	id := resp.Header().Get("X-Request-ID")
	if len(id) != 32 || resp.Code != 500 || resp.Body.String() != "{\"status\":\"internal_error\"}\n" {
		t.Fatal("unexpected error response")
	}
	pool.Close()
	if holdThroughShutdown {
		logger := log.GetLogger("db")
		if stop() || stop() || logger.DrainTimeouts() != 1 {
			t.Fatal("expected one drain timeout")
		}
		want := log.DrainStatus{Pending: 1001, PendingErrors: 1, InFlight: log.DEBUG}
		if got := w.DrainStatus(); got != want {
			t.Fatalf("at timeout: %+v", got)
		}
		unblock()
		for !w.DrainStatus().Stopped {
			select {
			case <-ctx.Done():
				t.Fatal("writer did not stop after release")
			case <-time.After(time.Millisecond):
			}
		}
		want.InFlight, want.Stopped = log.UNDEFINED, true
		if got := w.DrainStatus(); got != want || w.DroppedErrors() != 0 || w.WriteFailures() != 0 {
			t.Fatalf("after shutdown: %+v", got)
		}
		if strings.Count(dst.buf.String(), "[D]") != 1 || strings.Contains(dst.buf.String(), id) || strings.Count(app.String(), id) != 1 {
			t.Fatal("expected only the in-flight DEBUG and the separate application error")
		}
		return
	}
	unblock()
	if !stop() || w.DroppedErrors() != 0 || w.WriteFailures() != 0 {
		t.Fatal("failed to drain DB error")
	}
	if got := w.DrainStatus(); got != (log.DrainStatus{Stopped: true}) {
		t.Fatalf("unexpected unfinished events: %+v", got)
	}
	got := dst.buf.String()
	// Assert the order rather than a wall-clock deadline. The in-flight
	// DEBUG must finish, but the 1,000 queued DEBUGs must not delay ERROR.
	first, rest, _ := strings.Cut(got, "\n")
	second, backlog, _ := strings.Cut(rest, "\n")
	if !strings.Contains(first, "[D]") || !strings.Contains(second, "[E] operation=GetWorkspaceView outcome=failed") ||
		!strings.Contains(second, "request_id="+id) || strings.Count(backlog, "[D]") != 1000 {
		t.Fatal("expected the DB error immediately after the in-flight DEBUG")
	}
	if strings.Count(got, id) != 1 ||
		strings.Count(app.String(), id) != 1 || strings.Contains(got, "logo_color") || strings.Contains(got, "PRIVATE") {
		t.Fatal("missing, duplicated or unsafe diagnostic")
	}
}
