package main

import (
	"context"
	"errors"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type queryTracer struct {
	logger        *log.LoggerImpl
	slowThreshold time.Duration
}

func startDatabaseLogger(cfg setting.DatabaseLogConfig) pgx.QueryTracer {
	if cfg.Writer == nil {
		return nil
	}
	logger := log.GetLogger("db")
	logger.ReplaceAllWriters(cfg.Writer)
	return &queryTracer{logger: logger, slowThreshold: cfg.SlowThreshold}
}

type queryTraceKey struct{}
type queryTrace struct {
	started   time.Time
	operation string
}

// Keep state per call. Never retain SQL, arguments, connection details or errors.
func (t *queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, queryTraceKey{}, queryTrace{started: time.Now(), operation: db.QueryName(data.SQL)})
}

// pgx ends a query at Rows.Close. Elapsed time can include client scanning.
// A successful statement says nothing about authorization or a later commit.
func (t *queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	trace, ok := ctx.Value(queryTraceKey{}).(queryTrace)
	if !ok {
		return
	}
	elapsed := time.Since(trace.started)
	slow := t.slowThreshold > 0 && elapsed >= t.slowThreshold
	level, outcome := operationOutcome(trace.operation, data.Err, slow)
	// pgx traces Exec before Tx.Commit interprets the command tag.
	if trace.operation == "commit" {
		switch {
		case data.Err == nil && data.CommandTag.String() == "ROLLBACK":
			level, outcome = log.ERROR, "rolled_back"
		case data.Err != nil && commitOutcomeUnknown(data.Err):
			level, outcome = log.ERROR, "unknown"
		}
	}
	if level < t.logger.GetLevel() {
		return
	}
	t.logger.Log(0, &log.Event{Level: level, Caller: "PGX"},
		"operation=%s outcome=%s slow=%t duration_us=%d request_id=%s",
		trace.operation, outcome, slow, elapsed.Microseconds(), reqctx.RequestID(ctx))
}

// pgxpool discovers this optional interface on the configured query tracer.
var _ pgxpool.AcquireTracer = (*queryTracer)(nil)

const poolAcquireOperation = "pool_acquire"

type acquireTraceKey struct{}
type acquireTrace struct {
	poolAtStart *pgxpool.Stat
	started     time.Time
}

func (*queryTracer) TraceAcquireStart(ctx context.Context, pool *pgxpool.Pool, _ pgxpool.TraceAcquireStartData) context.Context {
	// At End a successful checkout already counts its own connection.
	// Sample before the timer. Pool-wide counters cannot measure this call's wait.
	return context.WithValue(ctx, acquireTraceKey{}, acquireTrace{
		poolAtStart: pool.Stat(),
		started:     time.Now(),
	})
}

// Acquire can include connecting, pinging or preparing a connection. Its
// duration is independent of the statement that follows a successful checkout.
func (t *queryTracer) TraceAcquireEnd(ctx context.Context, _ *pgxpool.Pool, data pgxpool.TraceAcquireEndData) {
	trace, ok := ctx.Value(acquireTraceKey{}).(acquireTrace)
	if !ok {
		return
	}
	elapsed := time.Since(trace.started)
	slow := t.slowThreshold > 0 && elapsed >= t.slowThreshold
	if !slow && data.Err == nil {
		return
	}
	level, outcome := operationOutcome(poolAcquireOperation, data.Err, slow)
	if level < t.logger.GetLevel() {
		return
	}
	s := trace.poolAtStart
	t.logger.Log(0, &log.Event{Level: level, Caller: "PGX"},
		"operation=%s outcome=%s slow=%t duration_us=%d pool_acquired_start=%d pool_max=%d pool_idle_start=%d pool_constructing_start=%d caller=%s request_id=%s",
		poolAcquireOperation, outcome, slow, elapsed.Microseconds(),
		s.AcquiredConns(), s.MaxConns(), s.IdleConns(), s.ConstructingConns(),
		db.AcquireCaller(ctx), reqctx.RequestID(ctx))
}

func operationOutcome(operation string, err error, slow bool) (log.Level, string) {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return log.WARN, "deadline"
	case errors.Is(err, context.Canceled):
		return log.WARN, "canceled"
	case err != nil && (operation == poolAcquireOperation || !errors.Is(err, pgx.ErrNoRows)):
		return log.ERROR, "failed"
	case slow:
		return log.WARN, "completed"
	default:
		return log.DEBUG, "completed"
	}
}
