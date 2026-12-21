package database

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
	logSQL        bool
	logger        *log.LoggerImpl
	slowThreshold time.Duration
}

// StartLogger installs the configured writer and returns the optional pool tracer.
func StartLogger(cfg setting.DatabaseLogConfig) pgx.QueryTracer {
	if cfg.Writer == nil {
		return nil
	}
	logger := log.GetLogger("db")
	logger.ReplaceAllWriters(cfg.Writer)
	return &queryTracer{logger: logger, slowThreshold: cfg.SlowThreshold, logSQL: cfg.LogSQL}
}

type queryTraceKey struct{}
type queryTrace struct {
	started   time.Time
	operation string
	statement string
}

// Only allowlisted templates can enter the trace. Never retain pgx arguments or raw errors.
func (t *queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	var trace queryTrace
	if t.logSQL {
		trace.operation, trace.statement = db.QueryLogSQL(data.SQL)
	} else {
		trace.operation = db.QueryName(data.SQL)
	}
	trace.started = time.Now()
	return context.WithValue(ctx, queryTraceKey{}, trace)
}

// pgx ends a query at Rows.Close. Elapsed time can include client scanning.
// A successful statement says nothing about authorization or a later commit.
func (t *queryTracer) TraceQueryEnd(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryEndData) {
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
	if trace.statement != "" && level == log.DEBUG {
		level = log.INFO
	}
	if level < t.logger.GetLevel() {
		return
	}
	// For a successful pool QueryRow, Scan releases the connection immediately
	// after closing the rows. Report both durations in one warning at Release.
	// Never defer errors or statements inside a transaction.
	if slow && data.Err == nil && conn != nil {
		hold, _ := conn.PgConn().CustomData()[poolHoldKey].(*poolHold)
		if hold != nil && hold.caller == trace.operation {
			hold.slowQuery = elapsed
			hold.statement = trace.statement
			return
		}
	}
	if trace.statement != "" {
		t.writeSQL(level, trace, elapsed, outcome, reqctx.RequestID(ctx), 0)
		return
	}
	t.logger.Log(0, &log.Event{Level: level, Caller: "PGX"},
		"operation=%s outcome=%s slow=%t duration_us=%d request_id=%s",
		trace.operation, outcome, slow, elapsed.Microseconds(), reqctx.RequestID(ctx))
}

// Keep one event per statement, including a slow QueryRow reported at Release.
func (t *queryTracer) writeSQL(
	level log.Level, trace queryTrace, elapsed time.Duration, outcome, requestID string, hold time.Duration,
) {
	label := "[SQL]"
	if t.slowThreshold > 0 && elapsed >= t.slowThreshold {
		label = "[Slow SQL Query]"
	}
	event := &log.Event{Level: level, Caller: "PGX"}
	if hold > 0 {
		t.logger.Log(0, event, "%s %s - %v operation=%s outcome=%s hold_us=%d request_id=%s",
			label, trace.statement, elapsed, trace.operation, outcome, hold.Microseconds(), requestID)
		return
	}
	t.logger.Log(0, event, "%s %s - %v operation=%s outcome=%s request_id=%s",
		label, trace.statement, elapsed, trace.operation, outcome, requestID)
}

// pgxpool discovers both optional interfaces on the configured query tracer.
var _ pgxpool.AcquireTracer = (*queryTracer)(nil)
var _ pgxpool.ReleaseTracer = (*queryTracer)(nil)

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
	if slow || data.Err != nil {
		level, outcome := operationOutcome(poolAcquireOperation, data.Err, slow)
		if level >= t.logger.GetLevel() {
			s := trace.poolAtStart
			t.logger.Log(0, &log.Event{Level: level, Caller: "PGX"},
				"operation=%s outcome=%s slow=%t duration_us=%d pool_acquired_start=%d pool_max=%d pool_idle_start=%d pool_constructing_start=%d caller=%s request_id=%s",
				poolAcquireOperation, outcome, slow, elapsed.Microseconds(),
				s.AcquiredConns(), s.MaxConns(), s.IdleConns(), s.ConstructingConns(),
				db.AcquireCaller(ctx), reqctx.RequestID(ctx))
		}
	}
	if data.Err == nil && data.Conn != nil && t.slowThreshold > 0 && t.logger.GetLevel() <= log.WARN {
		data.Conn.PgConn().CustomData()[poolHoldKey] = &poolHold{
			caller: db.AcquireCaller(ctx), requestID: reqctx.RequestID(ctx), started: time.Now(),
		}
	}
}

// Release has no context. The checked-out connection belongs to one borrower
// until Release, so keep only the lease's timing and fixed labels on it.
const poolHoldKey = "bescom.log.poolHold"

type poolHold struct {
	started           time.Time
	caller, requestID string
	slowQuery         time.Duration
	statement         string
}

// The hook runs before pgxpool decides whether to reuse or discard the connection.
func (t *queryTracer) TraceRelease(_ *pgxpool.Pool, data pgxpool.TraceReleaseData) {
	state := data.Conn.PgConn().CustomData()
	hold, ok := state[poolHoldKey].(*poolHold)
	if !ok {
		return
	}
	elapsed := time.Since(hold.started)
	delete(state, poolHoldKey)
	if elapsed < t.slowThreshold {
		return
	}
	if hold.slowQuery > 0 {
		if hold.statement != "" {
			trace := queryTrace{operation: hold.caller, statement: hold.statement}
			t.writeSQL(log.WARN, trace, hold.slowQuery, "completed", hold.requestID, elapsed)
			return
		}
		t.logger.Log(0, &log.Event{Level: log.WARN, Caller: "PGX"},
			"operation=%s outcome=completed slow=true duration_us=%d hold_us=%d request_id=%s",
			hold.caller, hold.slowQuery.Microseconds(), elapsed.Microseconds(), hold.requestID)
		return
	}
	t.logger.Log(0, &log.Event{Level: log.WARN, Caller: "PGX"},
		"operation=pool_hold slow=true duration_us=%d caller=%s request_id=%s",
		elapsed.Microseconds(), hold.caller, hold.requestID)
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
