package db

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type rollbackProbe struct {
	pgx.Tx
	rollback func(context.Context) error
}

func (tx rollbackProbe) Rollback(ctx context.Context) error { return tx.rollback(ctx) }

func TestRollbackTx(t *testing.T) {
	for _, tc := range []struct {
		name, id string
		err      error
		wantLog  bool
	}{
		{"success", "r1", nil, false},
		{"closed after commit", "r2", fmt.Errorf("wrapped: %w", pgx.ErrTxClosed), false},
		{"failure", "r3", errors.New("PRIVATE"), true},
		{"outside HTTP", "", errors.New("PRIVATE"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			writer := log.NewEventWriterBase("default", "memory", log.WriterMode{Level: log.ERROR})
			writer.OutputWriteCloser = util.NopCloser{Writer: &out}
			stop := log.StartDefault(writer)
			defer stop()

			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			wantID := tc.id
			if wantID == "" {
				wantID = "-"
			} else {
				ctx = reqctx.WithRequestID(ctx, tc.id)
			}
			var cleanup context.Context
			rollbackTx(ctx, rollbackProbe{rollback: func(c context.Context) error {
				deadline, ok := c.Deadline()
				if cleanup != nil || c.Err() != nil || !ok || time.Until(deadline) > 5*time.Second || reqctx.RequestID(c) != wantID {
					t.Fatal("invalid cleanup context or repeated rollback")
				}
				cleanup = c
				return tc.err
			}})
			if cleanup == nil || cleanup.Err() != context.Canceled || !stop() {
				t.Fatal("cleanup or log drain did not finish")
			}
			got := out.String()
			if !tc.wantLog && got != "" {
				t.Fatal("unexpected rollback log")
			}
			if tc.wantLog && (strings.Count(got, "[E] PostgreSQL transaction rollback failed type=") != 1 ||
				!strings.Contains(got, "request_id="+wantID) || strings.Contains(got, "PRIVATE")) {
				t.Fatal("expected one sanitized rollback error with request ID")
			}
		})
	}
}

func TestCommitError(t *testing.T) {
	pgErr := &pgconn.PgError{Code: "23505", Message: "PRIVATE"}
	var original *pgconn.PgError
	err := &CommitError{cause: pgErr}
	if !errors.As(err, &original) || original != pgErr || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("commit must preserve the cause without printing it")
	}
	for _, cause := range []error{pgx.ErrTxCommitRollback, context.DeadlineExceeded, context.Canceled} {
		if !errors.Is(&CommitError{cause: cause}, cause) {
			t.Fatal("lost commit cause")
		}
	}
}

func TestBeginError(t *testing.T) {
	for _, tc := range []struct {
		acquire bool
		label   string
	}{
		{true, "PostgreSQL pool acquire failed"},
		{false, "PostgreSQL BEGIN failed"},
	} {
		for _, cause := range []error{context.Canceled, context.DeadlineExceeded, errors.New("PRIVATE")} {
			err := &BeginError{acquire: tc.acquire, cause: cause}
			if err.Error() != tc.label || !errors.Is(err, cause) {
				t.Fatal("incorrect phase or lost cause")
			}
		}
	}
}
