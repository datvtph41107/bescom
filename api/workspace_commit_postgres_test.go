package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/internal/dbtest"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Withhold the first response bytes while pgx waits for COMMIT. The server
// has already processed the command, but pgx cannot read its command tag.
type commitReplyConn struct {
	net.Conn
	drop *atomic.Bool
}

func (c *commitReplyConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	if n > 0 && c.drop.Swap(false) {
		_ = c.Conn.Close()
		return 0, io.ErrUnexpectedEOF
	}
	return n, err
}

type commitProbe struct {
	t                  *testing.T
	abort, loseReply   bool
	drop               atomic.Bool
	xid                string
	commits, rollbacks int
}

func (p *commitProbe) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	switch db.QueryName(data.SQL) {
	case "rollback":
		p.rollbacks++
	case "commit":
		p.commits++
		// Use pgconn directly to avoid recursively invoking the pgx tracer.
		c := conn.PgConn()
		rows, err := c.Exec(ctx, "SELECT pg_current_xact_id()::text").ReadAll()
		if err != nil {
			p.t.Fatal(err)
		}
		p.xid = string(rows[0].Rows[0][0])
		if p.abort {
			// Simulate a swallowed statement error after reading Settings.
			_, err := c.Exec(ctx, "SELECT 1/0").ReadAll()
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "22012" || c.TxStatus() != 'E' {
				p.t.Fatal("expected aborted transaction before commit")
			}
		}
		p.drop.Store(p.loseReply)
	}
	return ctx
}

func (*commitProbe) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestWorkspaceCommitPostgres(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		abort, loseReply      bool
		wantStatus, wantCause string
	}{
		{"success", false, false, "committed", ""},
		{"rollback tag", true, false, "aborted", "PostgreSQL commit rolled back"},
		{"lost commit", false, true, "committed", "PostgreSQL commit outcome unknown"},
		{"lost rollback", true, true, "aborted", "PostgreSQL commit outcome unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			cfg := Config{Environment: "local"}
			pc, err := pgxpool.ParseConfig(dbtest.URL(t))
			if err != nil {
				t.Fatal("invalid test pool config")
			}
			probe := &commitProbe{t: t, abort: tc.abort, loseReply: tc.loseReply}
			pc.ConnConfig.Tracer = probe
			dial := pc.ConnConfig.DialFunc
			pc.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
				c, err := dial(ctx, network, addr)
				if err != nil {
					return nil, err
				}
				return &commitReplyConn{Conn: c, drop: &probe.drop}, nil
			}
			pool, err := pgxpool.NewWithConfig(ctx, pc)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			loadSettingsFixtures(t, ctx, pool)
			var out bytes.Buffer
			writer := log.NewEventWriterBase("default", "memory", log.WriterMode{Level: log.ERROR})
			writer.OutputWriteCloser = util.NopCloser{Writer: &out}
			stop := log.StartDefault(writer)
			defer stop()
			a := &authService{store: db.NewStore(pool), timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
			w := httptest.NewRecorder()
			req := settingsWriteRequest(t, "http://localhost").WithContext(ctx)
			ingress(cfg, HTTPLoggers{}, newRouter(a, http.NotFound)).ServeHTTP(w, req)
			if !stop() || probe.commits != 1 || probe.rollbacks != 0 || probe.drop.Load() {
				t.Fatal("unexpected commit, rollback or drain")
			}
			var status string
			if err := pool.QueryRow(ctx, "SELECT pg_xact_status($1::text::xid8)", probe.xid).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != tc.wantStatus {
				t.Fatalf("transaction status %q", status)
			}
			if tc.wantCause == "" {
				if w.Code != 200 || out.Len() != 0 {
					t.Fatal("expected successful read")
				}
				return
			}
			if w.Code != 500 || w.Body.String() != "{\"status\":\"internal_error\"}\n" {
				t.Fatal("unexpected Settings response")
			}
			id, got := w.Header().Get("X-Request-ID"), out.String()
			if len(id) != 32 || strings.Count(got, "[E]") != 1 || !strings.Contains(got, `auth request_id=`+id+` operation="workspace_settings_read" cause="`+tc.wantCause+`"`) {
				t.Fatal("expected one sanitized commit diagnostic with the request ID")
			}
		})
	}
}
