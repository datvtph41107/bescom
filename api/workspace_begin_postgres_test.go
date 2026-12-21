package api

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/db"
	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/internal/dbtest"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Hold the only connection after the two session queries, so the deadline
// expires specifically inside ExecTx and not during session lookup.
type beginStore struct {
	db.Store
	pool   *pgxpool.Pool
	hold   bool
	called bool
	err    error
}

func (s *beginStore) ExecTx(ctx context.Context, fn func(*db.Queries) error) error {
	if s.hold {
		conn, err := s.pool.Acquire(ctx)
		if err != nil {
			return err
		}
		defer conn.Release()
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 80*time.Millisecond)
		defer cancel()
	}
	s.err = s.Store.ExecTx(ctx, func(q *db.Queries) error {
		s.called = true
		return fn(q)
	})
	return s.err
}

type beginProbe struct {
	t            *testing.T
	fault        string
	begins, ends int
}

func (p *beginProbe) TraceQueryStart(ctx context.Context, c *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	switch db.QueryName(data.SQL) {
	case "commit", "rollback":
		p.ends++
	case "begin":
		p.begins++
		switch p.fault {
		case "rejected":
			// Inject a failed transaction AFTER checkout. PostgreSQL will
			// reject pgx's real BEGIN with 25P02. Bypass the query tracer.
			_, err := c.PgConn().Exec(ctx, "BEGIN; SELECT 1/0").ReadAll()
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "22012" || c.PgConn().TxStatus() != 'E' {
				p.t.Fatal("expected aborted test transaction")
			}
		case "deadline":
			expired, cancel := context.WithTimeout(ctx, 0)
			cancel()
			return expired
		}
	}
	return ctx
}

func (*beginProbe) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestWorkspaceBeginPostgres(t *testing.T) {
	for _, tc := range []struct {
		fault, phase, cause string
	}{
		{"pool", "PostgreSQL pool acquire failed", "context deadline exceeded"},
		{"deadline", "PostgreSQL BEGIN failed", "context deadline exceeded"},
		{"rejected", "PostgreSQL BEGIN failed", "SQLSTATE 25P02"},
	} {
		t.Run(tc.fault, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			probe := &beginProbe{t: t, fault: tc.fault}
			cfg, pool := settingsTestPool(t, ctx, probe)
			store := &beginStore{Store: db.NewStore(pool), pool: pool, hold: tc.fault == "pool"}
			var out bytes.Buffer
			writer := log.NewEventWriterBase("default", "memory", log.WriterMode{Level: log.ERROR})
			writer.OutputWriteCloser = util.NopCloser{Writer: &out}
			stop := log.StartDefault(writer)
			defer stop()
			a := &authService{store: store, timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
			w := httptest.NewRecorder()
			req := settingsWriteRequest(t, "http://localhost").WithContext(ctx)
			ingress(cfg, HTTPLoggers{}, newRouter(a, http.NotFound)).ServeHTTP(w, req)
			if !stop() || w.Code != 500 || w.Body.String() != "{\"status\":\"internal_error\"}\n" {
				t.Fatal("unexpected response or drain timeout")
			}
			// Discarding a busy or closed connection is asynchronous. Reacquire
			// the only slot before reading the final pool counters.
			if err := pool.Ping(ctx); err != nil {
				t.Fatal(err)
			}
			if store.called || probe.ends != 0 || pool.Stat().AcquiredConns() != 0 {
				t.Fatal("callback, transaction cleanup or connection leak after failed start")
			}
			if store.hold {
				if probe.begins != 0 || pool.Stat().CanceledAcquireCount() != 1 {
					t.Fatal("expected one canceled acquire and no BEGIN")
				}
			} else if probe.begins != 1 || pool.Stat().CanceledAcquireCount() != 0 {
				t.Fatal("expected exactly one BEGIN after checkout")
			}
			if tc.fault == "rejected" {
				var pgErr *pgconn.PgError
				if !errors.As(store.err, &pgErr) || pgErr.Code != "25P02" {
					t.Fatal("lost server rejection")
				}
			} else if !errors.Is(store.err, context.DeadlineExceeded) {
				t.Fatal("lost deadline")
			}
			id, got := w.Header().Get("X-Request-ID"), out.String()
			if len(id) != 32 || strings.Count(got, "[E]") != 1 || !strings.Contains(got, `auth request_id=`+id+` operation="workspace_settings_read" cause="`+tc.phase) ||
				!strings.Contains(got, tc.cause) || strings.Contains(got, "current transaction is aborted") || strings.Contains(got, "PRIVATE") {
				t.Fatal("expected one sanitized diagnostic for the correct phase")
			}
		})
	}
}

func TestExecTxPanicReleasesPostgres(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	var out bytes.Buffer
	logConfig, stop := dbtest.LoggerConfig(t, &out, "warn", time.Nanosecond)
	tracer := database.StartLogger(logConfig)
	_, pool := settingsTestPool(t, ctx, tracer)
	func() {
		defer func() {
			if recover() != "test panic" {
				t.Fatal("lost callback panic")
			}
		}()
		_ = db.NewStore(pool).ExecTx(reqctx.WithRequestID(ctx, "panic"), func(*db.Queries) error { panic("test panic") })
	}()
	// A premature release would discard the active connection and its temp tables.
	if pool.Stat().AcquiredConns() != 0 {
		t.Fatal("connection still held after panic")
	}
	if _, err := pool.Exec(ctx, "SELECT 1 FROM pg_temp.workspaces"); err != nil {
		t.Fatal(err)
	}
	if !stop() {
		t.Fatal("drain timeout")
	}
	var ops []string
	for line := range strings.Lines(out.String()) {
		if strings.Contains(line, " request_id=panic") {
			_, op, _ := strings.Cut(line, "operation=")
			ops = append(ops, strings.Fields(op)[0])
		}
	}
	if strings.Join(ops, " ") != "pool_acquire begin rollback pool_hold" {
		t.Fatal("unexpected panic cleanup order", ops)
	}
}
