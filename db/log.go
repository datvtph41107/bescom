package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/datvtph41107/bescom/modules/log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// queryTracer adapts pgx to the database logger, so modules/log stays unaware of pgx.
type queryTracer struct {
	logger *log.LoggerImpl
	logSQL bool
	slow   time.Duration
}

type traceKey struct{}

type queryTrace struct {
	sql   string
	start time.Time
}

// data.Args can hold personal data or secrets and is never kept.
func (t *queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, traceKey{}, queryTrace{sql: data.SQL, start: time.Now()})
}

func (t *queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	trace, ok := ctx.Value(traceKey{}).(queryTrace)
	if !ok {
		return
	}
	elapsed := time.Since(trace.start)
	switch {
	case errors.Is(data.Err, context.Canceled):
		t.write(log.WARN, "[Canceled SQL]", trace.sql, elapsed, "")
	case data.Err != nil:
		t.write(log.ERROR, "[Failed SQL]", trace.sql, elapsed, ", "+errorLabel(data.Err))
	case elapsed >= t.slow:
		t.write(log.WARN, "[Slow SQL]", trace.sql, elapsed, "")
	case t.logSQL:
		t.write(log.INFO, "[SQL]", trace.sql, elapsed, "")
	}
}

func (t *queryTracer) write(level log.Level, label, sql string, elapsed time.Duration, suffix string) {
	if level < t.logger.GetLevel() {
		return
	}
	t.logger.Log(0, log.Event{Level: level, Caller: "Database"}, "%s %s - %s%s",
		label, statement(sql), log.Milliseconds(elapsed), suffix)
}

// statement folds a query onto one line. The comment that sqlc puts first becomes a
// plain name, because it would comment out everything after it on that line.
func statement(sql string) string {
	prefix := ""
	if query, ok := strings.CutPrefix(sql, "-- name: "); ok {
		header, body, _ := strings.Cut(query, "\n")
		name, _, _ := strings.Cut(header, " ")
		prefix, sql = name+": ", body
	}
	return prefix + strings.Join(strings.Fields(sql), " ")
}

// errorLabel omits driver messages because they can quote argument values.
func errorLabel(err error) string {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return "SQLSTATE " + pgErr.Code
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded.Error()
	}
	return fmt.Sprintf("%T", err)
}
