package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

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
	<-s.release
	return s.buf.Write(p)
}

// Keep the DB writer blocked until both healthy and failing requests finish.
func TestWorkspaceQueueOverflowPostgres(t *testing.T) {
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
	w := log.NewEventWriterBase("db", "memory", log.WriterMode{Level: log.DEBUG, Flags: log.FlagsFromBits(log.Llevelinitial)})
	w.OutputWriteCloser = util.NopCloser{Writer: dst}
	cfg, pool := settingsTestPool(t, ctx, startDatabaseLogger(setting.DatabaseLogConfig{Writer: w}))
	a := &authService{store: db.NewStore(pool), timeout: 10 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	handler := ingress(cfg, httpLoggers{}, newRouter(a, http.NotFound))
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
	unblock()
	if !stop() || w.DroppedErrors() != 0 || w.WriteFailures() != 0 {
		t.Fatal("failed to drain DB error")
	}
	got := dst.buf.String()
	if strings.Count(got, id) != 1 || !strings.Contains(got, "[E] operation=GetWorkspaceView outcome=failed") ||
		strings.Count(app.String(), id) != 1 || strings.Contains(got, "logo_color") || strings.Contains(got, "PRIVATE") {
		t.Fatal("missing, duplicated or unsafe diagnostic")
	}
}
