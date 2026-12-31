package db

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/datvtph41107/bescom/modules/log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestQueryTracer(t *testing.T) {
	for _, tc := range []struct {
		name    string
		logSQL  bool
		elapsed time.Duration
		err     error
		want    string
	}{
		{"fast query stays quiet", false, time.Millisecond, nil, ""},
		{"LOG_SQL", true, time.Millisecond, nil, "[I] [SQL] GetThing: SELECT $1 - 1.0ms"},
		{"slow", false, time.Second, nil, "[W] [Slow SQL] GetThing: SELECT $1 - 1000.0ms"},
		{"server error", false, 0, &pgconn.PgError{Code: "22P02", Message: "invalid input: private"}, "[E] [Failed SQL] GetThing: SELECT $1 - 0.0ms, SQLSTATE 22P02"},
		{"driver error", false, 0, errors.New("cannot encode private"), "[E] [Failed SQL] GetThing: SELECT $1 - 0.0ms, *errors.errorString"},
		{"client left", false, 0, context.Canceled, "[W] [Canceled SQL] GetThing: SELECT $1 - 0.0ms"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var out bytes.Buffer
				tracer := &queryTracer{
					logger: log.NewLoggerWithWriters(log.EventWriter{Mode: log.WriterMode{Level: log.INFO}, Output: &out}),
					logSQL: tc.logSQL, slow: time.Second,
				}
				ctx := tracer.TraceQueryStart(t.Context(), nil, pgx.TraceQueryStartData{SQL: "-- name: GetThing :one\nSELECT\n\t$1", Args: []any{"private"}})
				time.Sleep(tc.elapsed)
				tracer.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{Err: tc.err})
				got := strings.TrimSpace(out.String())
				if !strings.HasSuffix(got, tc.want) || (tc.want == "") != (got == "") || strings.Contains(got, "private") {
					t.Fatalf("got %q, want suffix %q", got, tc.want)
				}
			})
		})
	}
}

func TestStatementWithoutName(t *testing.T) {
	if got := statement("begin"); got != "begin" {
		t.Fatalf("got %q", got)
	}
}
