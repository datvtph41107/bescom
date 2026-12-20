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
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Observe the first checkout of each HTTP request without changing its timer.
type acquireProbe struct {
	pgx.QueryTracer
	pgxpool.AcquireTracer
	started chan string
}

func (p *acquireProbe) TraceAcquireStart(ctx context.Context, pool *pgxpool.Pool, d pgxpool.TraceAcquireStartData) context.Context {
	ctx = p.AcquireTracer.TraceAcquireStart(ctx, pool, d)
	if id := reqctx.RequestID(ctx); id != "-" {
		select {
		case p.started <- id:
		default:
		}
	}
	return ctx
}

func TestWorkspacePoolAcquire100Postgres(t *testing.T) {
	const n = 100
	const threshold = 100 * time.Millisecond
	var out bytes.Buffer
	tracer, stop := testDBLogger(t, &out, "warn", threshold)
	probe := &acquireProbe{QueryTracer: tracer, AcquireTracer: tracer.(pgxpool.AcquireTracer), started: make(chan string, n)}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cfg, pool := settingsTestPool(t, ctx, probe)
	a := &authService{store: db.NewStore(pool), timeout: 10 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	handler := ingress(cfg, httpLoggers{}, newRouter(a, http.NotFound))
	held, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Release()
	var wg sync.WaitGroup
	responses := make(chan string, n)
	for range n {
		req := settingsWriteRequest(t, "http://localhost").WithContext(ctx)
		wg.Go(func() {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Errorf("status %d", w.Code)
			}
			responses <- w.Header().Get("X-Request-ID")
		})
	}
	// All requests are inside Acquire before the only pool slot is released.
	waiting := make(map[string]bool, n)
	for range n {
		select {
		case id := <-probe.started:
			waiting[id] = true
		case <-ctx.Done():
			held.Release()
			wg.Wait()
			t.Fatal("requests did not reach pool")
		}
	}
	time.Sleep(threshold + 10*time.Millisecond)
	held.Release()
	wg.Wait()
	close(responses)
	if !stop() || len(waiting) != n || pool.Stat().AcquiredConns() != 0 {
		t.Fatal("unexpected request count, pool state or log drain")
	}
	// Later checkouts may also cross the threshold on a busy machine.
	warned := make(map[string]bool, n)
	for line := range strings.Lines(out.String()) {
		if strings.Contains(line, "[W] operation=pool_acquire outcome=completed slow=true duration_us=") {
			_, id, _ := strings.Cut(line, "request_id=")
			warned[strings.TrimSpace(id)] = true
		}
	}
	for id := range responses {
		if len(id) != 32 || !waiting[id] || !warned[id] {
			t.Fatal("missing, mismatched or duplicate request ID")
		}
		delete(waiting, id)
	}
	if len(waiting) != 0 {
		t.Fatal("missing responses")
	}
}
