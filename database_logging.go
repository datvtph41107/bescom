package main

import (
	"context"
	"errors"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/jackc/pgx/v5"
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
	level, outcome := queryOutcome(data.Err, slow)
	if level < t.logger.GetLevel() {
		return
	}
	id, _ := ctx.Value(requestIDKey{}).(string)
	if id == "" {
		id = "-"
	}
	t.logger.Log(0, &log.Event{Level: level, Caller: "PGX"},
		"operation=%s outcome=%s slow=%t duration_us=%d request_id=%s",
		trace.operation, outcome, slow, elapsed.Microseconds(), id)
}

func queryOutcome(err error, slow bool) (log.Level, string) {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return log.WARN, "deadline"
	case errors.Is(err, context.Canceled):
		return log.WARN, "canceled"
	case err != nil && !errors.Is(err, pgx.ErrNoRows):
		return log.ERROR, "failed"
	case slow:
		return log.WARN, "completed"
	default:
		return log.DEBUG, "completed"
	}
}
