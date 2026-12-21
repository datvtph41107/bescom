package api

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/db"
	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/internal/dbtest"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Observe the first checkout of each HTTP request without changing its timer.
type acquireProbe struct {
	pgx.QueryTracer
	pgxpool.AcquireTracer
	pgxpool.ReleaseTracer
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
	logConfig, stop := dbtest.LoggerConfig(t, &out, "warn", threshold)
	tracer := database.StartLogger(logConfig)
	probe := &acquireProbe{
		QueryTracer: tracer, AcquireTracer: tracer.(pgxpool.AcquireTracer),
		ReleaseTracer: tracer.(pgxpool.ReleaseTracer), started: make(chan string, n),
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cfg, pool := settingsTestPool(t, ctx, probe)
	a := &authService{store: db.NewStore(pool), timeout: 10 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	handler := ingress(cfg, HTTPLoggers{}, newRouter(a, http.NotFound))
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
		if strings.Contains(line, "[W] operation=pool_acquire outcome=completed slow=true duration_us=") &&
			strings.Contains(line, " caller=GetBoundBrowserSession ") {
			if !strings.Contains(line, " pool_acquired_start=1 pool_max=1 pool_idle_start=0 pool_constructing_start=0 ") {
				t.Fatal("missing full pool at checkout start", line)
			}
			_, id, _ := strings.Cut(line, "request_id=")
			id = strings.TrimSpace(id)
			if warned[id] {
				t.Fatal("duplicate pool warning")
			}
			warned[id] = true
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

// Force every checkout over the threshold so the test also covers the two
// later callers without depending on scheduling or a slow PostgreSQL server.
func TestWorkspaceAcquireCallersPostgres(t *testing.T) {
	var out bytes.Buffer
	logConfig, stop := dbtest.LoggerConfig(t, &out, "warn", time.Nanosecond)
	tracer := database.StartLogger(logConfig)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cfg, pool := settingsTestPool(t, ctx, tracer)
	a := &authService{store: db.NewStore(pool), timeout: 5 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	w := httptest.NewRecorder()
	ingress(cfg, HTTPLoggers{}, newRouter(a, http.NotFound)).ServeHTTP(w, settingsWriteRequest(t, "http://localhost").WithContext(ctx))
	id := w.Header().Get("X-Request-ID")
	if !stop() || w.Code != http.StatusOK || len(id) != 32 {
		t.Fatal("incomplete Settings request or log drain")
	}
	want := []string{"GetBoundBrowserSession", "GetSessionUser", "ExecTx"}
	var holds []string
	for line := range strings.Lines(out.String()) {
		if !strings.Contains(line, " request_id="+id) {
			continue
		}
		if strings.Contains(line, " operation=pool_hold ") {
			if !strings.Contains(line, "[W] operation=pool_hold slow=true duration_us=") ||
				!strings.Contains(line, " caller=ExecTx ") {
				t.Fatal("unexpected separate hold warning", line)
			}
			holds = append(holds, "ExecTx")
			continue
		}
		if !strings.Contains(line, " operation=pool_acquire ") {
			if strings.Contains(line, " hold_us=") {
				_, op, _ := strings.Cut(line, "operation=")
				holds = append(holds, strings.Fields(op)[0])
			}
			if strings.Contains(line, " caller=") || strings.Contains(line, " pool_") {
				t.Fatal("pool fields leaked into SQL event")
			}
			continue
		}
		// The single warm connection is idle at Start and in use at End.
		if !strings.Contains(line, " pool_acquired_start=0 pool_max=1 pool_idle_start=1 pool_constructing_start=0 ") {
			t.Fatal("expected idle connection at checkout start", line)
		}
		if len(want) == 0 || !strings.Contains(line, " caller="+want[0]+" ") {
			t.Fatal("unexpected pool caller", line)
		}
		want = want[1:]
	}
	if len(want) != 0 {
		t.Fatal("missing pool callers", want)
	}
	if strings.Join(holds, " ") != "GetBoundBrowserSession GetSessionUser ExecTx" {
		t.Fatal("expected one hold measurement per checkout", holds)
	}
}
