package db_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/db"
	"github.com/datvtph41107/bescom/db/dbtest"
	"github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
)

func TestExecTx(t *testing.T) {
	url := dbtest.URL(t)
	conn := dbtest.Connect(t, url)
	old := setting.Database
	t.Cleanup(func() { setting.Database = old })
	// One connection, so a transaction that is left open blocks the next case.
	setting.Database.URL = url + "&pool_max_conns=1"
	setting.Database.SlowQueryThreshold = time.Minute

	var sqlLog bytes.Buffer
	logger := log.GetLogger("database")
	logger.ReplaceAllWriters(log.EventWriter{Mode: log.WriterMode{Level: log.INFO}, Output: &sqlLog})
	t.Cleanup(func() { logger.ReplaceAllWriters() })

	pool, err := db.Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	backend := func() (pid int) {
		if err := pool.QueryRow(t.Context(), "SELECT pg_backend_pid()").Scan(&pid); err != nil {
			t.Fatal(err)
		}
		return pid
	}

	failure := errors.New("business rule")
	for _, tc := range []struct {
		name           string
		after          func(ctx context.Context, cancel func(), q *sqlc.Queries) error
		want           error
		saved          bool
		keepConnection bool
		log            string
	}{
		{"commit", func(context.Context, func(), *sqlc.Queries) error { return nil }, nil, true, true, ""},
		{"error", func(context.Context, func(), *sqlc.Queries) error { return failure }, failure, false, true, ""},
		{"panic", func(context.Context, func(), *sqlc.Queries) error { panic(failure) }, failure, false, true, ""},
		{"client leaves between queries", func(ctx context.Context, cancel func(), _ *sqlc.Queries) error {
			cancel()
			return ctx.Err()
		}, context.Canceled, false, true, ""},
		{"client leaves before the next query", func(ctx context.Context, cancel func(), q *sqlc.Queries) error {
			cancel()
			_, err := q.GetPublicProfile(ctx, "lan")
			return err
		}, context.Canceled, false, true, "[Canceled SQL]"},
		{"client leaves during a query", func(ctx context.Context, cancel func(), q *sqlc.Queries) error {
			if _, err := conn.Exec(t.Context(), "BEGIN; LOCK TABLE users"); err != nil {
				return err
			}
			defer func() { _, _ = conn.Exec(context.Background(), "ROLLBACK") }()
			time.AfterFunc(50*time.Millisecond, cancel)
			_, err := q.GetPublicProfile(ctx, "lan")
			return err
		}, context.Canceled, false, false, "[Canceled SQL]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := conn.Exec(t.Context(), "TRUNCATE user_profiles"); err != nil {
				t.Fatal(err)
			}
			before := backend()
			sqlLog.Reset()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			err := func() (err error) {
				defer func() {
					if r := recover(); r != nil {
						err = r.(error)
					}
				}()
				return db.NewStore(pool).ExecTx(ctx, func(q *sqlc.Queries) error {
					if err := q.UpsertUserProfile(ctx, sqlc.UpsertUserProfileParams{UserID: 1, Occupation: "learner"}); err != nil {
						return err
					}
					return tc.after(ctx, cancel, q)
				})
			}()
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			var rows int
			if err := conn.QueryRow(t.Context(), "SELECT count(*) FROM user_profiles").Scan(&rows); err != nil {
				t.Fatal(err)
			}
			if saved := rows == 1; saved != tc.saved {
				t.Errorf("saved=%v, want %v", saved, tc.saved)
			}
			if kept := backend() == before; kept != tc.keepConnection {
				t.Errorf("connection kept=%v, want %v", kept, tc.keepConnection)
			}
			if got := sqlLog.String(); strings.Count(got, "\n") != strings.Count(tc.log, "[") || !strings.Contains(got, tc.log) {
				t.Errorf("database log %q", got)
			}
		})
	}
}
