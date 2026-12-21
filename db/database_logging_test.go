package database

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/internal/dbtest"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDatabaseLoggingConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.ini")
	for _, tc := range []struct {
		ini     string
		invalid bool
	}{
		{"", false}, {"logger.db.MODE=", false}, {"logger.db.MODE=file", true},
		{"logger.db.MODE=console\n[log.db]\nLEVEL=private", true},
		{"logger.db.MODE=console\n[log.db]\nSLOW_THRESHOLD=-1s", true},
	} {
		if err := os.WriteFile(path, []byte("[log]\n"+tc.ini), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := setting.LoadLogConfig(path, log.DEBUG)
		if (err != nil) != tc.invalid || StartLogger(cfg.Database) != nil {
			t.Fatal(tc.ini, err)
		}
	}
}

func TestDatabaseLogger(t *testing.T) {
	var out bytes.Buffer
	logConfig, stop := dbtest.LoggerConfig(t, &out, "warn", time.Hour)
	tracer := StartLogger(logConfig)
	var wg sync.WaitGroup
	for i, tc := range []struct {
		sql  string
		err  error
		slow bool
	}{
		{"begin", nil, false}, {"commit", nil, true}, {"rollback", context.Canceled, false},
		{"-- name: GetWorkspaceView :one\nSELECT 'PRIVATE'", &pgconn.PgError{Message: "PRIVATE", Detail: "PRIVATE", Code: "PRIVATE"}, true},
		{"other", fmt.Errorf("PRIVATE: %w", context.DeadlineExceeded), false},
		{"other", pgx.ErrNoRows, false},
	} {
		wg.Go(func() {
			ctx := reqctx.WithRequestID(t.Context(), fmt.Sprintf("req%d", i))
			ctx = tracer.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{SQL: tc.sql, Args: []any{"PRIVATE"}})
			// Set elapsed time without relying on scheduler timing.
			span := ctx.Value(queryTraceKey{}).(queryTrace)
			if tc.slow {
				span.started = time.Now().Add(-time.Hour)
			}
			ctx = context.WithValue(ctx, queryTraceKey{}, span)
			tracer.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{Err: tc.err, CommandTag: pgconn.NewCommandTag("PRIVATE")})
		})
	}
	wg.Wait()
	if !stop() {
		t.Fatal("drain timeout")
	}
	got := out.String()
	if strings.Contains(got, "PRIVATE") || strings.Count(got, "[db]") != 4 {
		t.Fatal(got)
	}
	for _, pair := range [][2]string{
		{"[W] operation=commit outcome=completed slow=true", "req1"},
		{"[W] operation=rollback outcome=canceled", "req2"},
		{"[E] operation=other outcome=failed slow=true", "req3"},
		{"[W] operation=other outcome=deadline", "req4"},
	} {
		found := false
		for line := range strings.Lines(got) {
			if strings.Contains(line, pair[0]) && strings.Contains(line, "request_id="+pair[1]) {
				found = true
			}
		}
		if !found {
			t.Fatal(pair, got)
		}
	}
}

func TestDatabaseLoggerCommitResult(t *testing.T) {
	var out bytes.Buffer
	logConfig, stop := dbtest.LoggerConfig(t, &out, "error", time.Hour)
	tracer := StartLogger(logConfig)
	for _, result := range []pgx.TraceQueryEndData{
		{CommandTag: pgconn.NewCommandTag("COMMIT")},
		{CommandTag: pgconn.NewCommandTag("ROLLBACK")},
		{Err: fmt.Errorf("PRIVATE connection")},
		{Err: &pgconn.PgError{Code: "23505", Message: "PRIVATE"}},
	} {
		ctx := tracer.TraceQueryStart(t.Context(), nil, pgx.TraceQueryStartData{SQL: "commit"})
		tracer.TraceQueryEnd(ctx, nil, result)
	}
	if !stop() {
		t.Fatal("drain timeout")
	}
	got := out.String()
	if strings.Count(got, "[E] operation=commit ") != 3 || strings.Contains(got, "PRIVATE") {
		t.Fatal("unexpected commit diagnostics")
	}
	for _, outcome := range []string{"rolled_back", "unknown", "failed"} {
		if strings.Count(got, "outcome="+outcome+" ") != 1 {
			t.Fatal(outcome)
		}
	}
}

func TestCommitUnknownSQLState(t *testing.T) {
	for _, code := range []string{"08007", "40003"} {
		err := &pgconn.PgError{Code: code, Message: "PRIVATE"}
		if !commitOutcomeUnknown(err) || KnownOperationError(err).Error() != "SQLSTATE "+code {
			t.Fatal("inconclusive SQLSTATE reported as a rejection")
		}
	}
}

func TestDatabaseLoggerAcquire(t *testing.T) {
	// The pool is lazy. These synthetic callbacks need no PostgreSQL server.
	pool, err := pgxpool.New(t.Context(), "pool_max_conns=4 pool_min_conns=0 pool_min_idle_conns=0")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	for _, tc := range []struct {
		name, level string
		threshold   time.Duration
	}{
		{"debug skips fast checkout", "debug", time.Hour},
		{"zero disables slow warnings", "warn", 0},
		{"errors only", "error", time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			logConfig, stop := dbtest.LoggerConfig(t, &out, tc.level, tc.threshold)
			tracer := StartLogger(logConfig)
			acquire := tracer.(pgxpool.AcquireTracer)
			end := func(ctx context.Context, err error) {
				acquire.TraceAcquireEnd(ctx, pool, pgxpool.TraceAcquireEndData{Err: err})
			}
			// No start, no duration. Complete overlapping calls in reverse order.
			end(t.Context(), fmt.Errorf("PRIVATE"))
			start := func(id string) context.Context {
				return acquire.TraceAcquireStart(reqctx.WithRequestID(t.Context(), id), pool, pgxpool.TraceAcquireStartData{})
			}
			slow := start("slow")
			trace := slow.Value(acquireTraceKey{}).(acquireTrace)
			trace.started = time.Now().Add(-2 * time.Hour)
			slow = context.WithValue(slow, acquireTraceKey{}, trace)
			end(start("fast"), nil)
			end(slow, nil)
			end(start("deadline"), fmt.Errorf("PRIVATE: %w", context.DeadlineExceeded))
			end(start("cancel"), context.Canceled)
			end(acquire.TraceAcquireStart(t.Context(), pool, pgxpool.TraceAcquireStartData{}), fmt.Errorf("PRIVATE"))
			if !stop() {
				t.Fatal("drain timeout")
			}
			got := out.String()
			if strings.Contains(got, "PRIVATE") {
				t.Fatal(got)
			}
			expected := map[string]string{
				"request_id=-": "[E] operation=pool_acquire outcome=failed slow=false",
			}
			if tc.level != "error" {
				expected["request_id=deadline"] = "[W] operation=pool_acquire outcome=deadline slow=false"
				expected["request_id=cancel"] = "[W] operation=pool_acquire outcome=canceled slow=false"
			}
			if tc.threshold > 0 && tc.level == "debug" {
				expected["request_id=slow"] = "[W] operation=pool_acquire outcome=completed slow=true"
			}
			for line := range strings.Lines(got) {
				fields := strings.Fields(line)
				id := fields[len(fields)-1]
				if expected[id] == "" || !strings.Contains(line, expected[id]+" duration_us=") ||
					!strings.Contains(line, " pool_acquired_start=0 pool_max=4 pool_idle_start=0 pool_constructing_start=0 caller=- "+id) {
					t.Fatal(line)
				}
				delete(expected, id)
			}
			if len(expected) != 0 {
				t.Fatal("missing acquire events", expected)
			}
		})
	}
}

func TestDatabaseLoggerHoldCleanupPostgres(t *testing.T) {
	var out bytes.Buffer
	logConfig, stop := dbtest.LoggerConfig(t, &out, "warn", time.Hour)
	tracer := StartLogger(logConfig)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	pool, err := Open(ctx, dbtest.URL(t), "local", 3*time.Second, tracer)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	for _, id := range []string{"fast", "slow"} {
		conn, err := pool.Acquire(reqctx.WithRequestID(ctx, id))
		if err != nil {
			t.Fatal(err)
		}
		state := conn.Conn().PgConn().CustomData()
		state["unrelated"] = true
		hold, ok := state[poolHoldKey].(*poolHold)
		if !ok || hold.requestID != id {
			conn.Release()
			t.Fatal("missing current borrower")
		}
		if id == "slow" {
			hold.started = time.Now().Add(-2 * time.Hour)
		}
		conn.Release()
		conn.Release()
		// AcquireAllIdle bypasses TraceAcquireStart/End, exposing stale state.
		idle := pool.AcquireAllIdle(ctx)
		if len(idle) != 1 {
			t.Fatal("expected one idle connection")
		}
		state = idle[0].Conn().PgConn().CustomData()
		_, stale := state[poolHoldKey]
		preserved := state["unrelated"] == true
		idle[0].Release()
		if stale || !preserved {
			t.Fatal("incorrect cleanup at release")
		}
	}
	if !stop() || strings.Count(out.String(), "operation=pool_hold ") != 1 ||
		!strings.Contains(out.String(), " caller=- request_id=slow") {
		t.Fatal("expected exactly one slow hold")
	}
}

func TestDatabaseSQLConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.ini")
	for _, tc := range []struct {
		mode, flag, level string
		enabled, invalid  bool
		want              log.Level
	}{
		{"", "true", "", false, false, log.NONE},
		{"console", "", "", false, false, log.WARN},
		{"console", "false", "debug", false, false, log.DEBUG},
		{"console", "true", "", true, false, log.INFO},
		{"console", "true", "warn", true, false, log.WARN},
		{"console", "invalid", "", false, true, log.NONE},
	} {
		ini := "[log]\nlogger.router.MODE=\nlogger.db.MODE=" + tc.mode + "\n[database]\n"
		if tc.flag != "" {
			ini += "LOG_SQL=" + tc.flag + "\n"
		}
		if tc.level != "" {
			ini += "[log.db]\nLEVEL=" + tc.level + "\n"
		}
		if err := os.WriteFile(path, []byte(ini), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := setting.LoadLogConfig(path, log.DEBUG)
		if (err != nil) != tc.invalid {
			t.Fatalf("%+v: %v", tc, err)
		}
		if err != nil {
			continue
		}
		db := cfg.Database
		level := log.NONE
		if db.Writer != nil {
			level = db.Writer.GetLevel()
		}
		if level != tc.want || db.LogSQL != tc.enabled {
			t.Fatalf("%+v: level=%v enabled=%v", tc, level, db.LogSQL)
		}
	}
}

func TestDatabaseSQLNeverLogsArgumentsOrUnknownText(t *testing.T) {
	var out bytes.Buffer
	cfg, stop := dbtest.LoggerConfig(t, &out, "info", 0)
	cfg.LogSQL = true
	tracer := StartLogger(cfg)
	ctx := reqctx.WithRequestID(t.Context(), "request-01")
	for _, tc := range []struct {
		sql string
		err error
		tag string
	}{
		{"begin", nil, "BEGIN"},
		{"commit", nil, "ROLLBACK"},
		{"rollback", context.Canceled, ""},
		{"-- name: GetWorkspaceKind :one\nSELECT 'PRIVATE'\n", &pgconn.PgError{Message: "PRIVATE", Detail: "PRIVATE"}, "PRIVATE"},
		{"SELECT 'PRIVATE'\n[SQL] fake", nil, "PRIVATE"},
	} {
		q := tracer.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{SQL: tc.sql, Args: []any{"PRIVATE"}})
		tracer.TraceQueryEnd(q, nil, pgx.TraceQueryEndData{Err: tc.err, CommandTag: pgconn.NewCommandTag(tc.tag)})
	}
	if !stop() {
		t.Fatal("drain timeout")
	}
	got := out.String()
	if strings.Contains(got, "PRIVATE") || strings.Count(got, "request_id=request-01") != 4 || strings.Count(got, "[SQL]") != 3 {
		t.Fatal(got)
	}
	for _, want := range []string{"[I] [SQL] BEGIN - ", "[E] [SQL] COMMIT - ", "operation=commit outcome=rolled_back", "[W] [SQL] ROLLBACK - ", "operation=other outcome=failed"} {
		if !strings.Contains(got, want) {
			t.Fatal(want, got)
		}
	}
}
