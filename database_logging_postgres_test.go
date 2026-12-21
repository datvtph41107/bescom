package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Opt in with a disposable PostgreSQL database. All fixtures are session-local.
// A one-connection pool keeps the same temporary tables across transactions.
func settingsTestConfig(t testing.TB) config {
	t.Helper()
	raw := os.Getenv("BESCOM_TEST_POSTGRES_URL")
	if raw == "" {
		t.Skip("set BESCOM_TEST_POSTGRES_URL for the PostgreSQL integration test")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatal("invalid test PostgreSQL URL")
	}
	params := u.Query()
	params.Set("pool_max_conns", "1")
	params.Set("search_path", "pg_temp,pg_catalog")
	u.RawQuery = params.Encode()
	return config{Environment: "local", DatabaseURL: u.String(), DBConnectTimeout: 3 * time.Second}
}

func settingsTestPool(t testing.TB, ctx context.Context, tracer pgx.QueryTracer) (config, *pgxpool.Pool) {
	t.Helper()
	cfg := settingsTestConfig(t)
	pool, err := openDatabase(ctx, cfg, tracer)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	loadSettingsFixtures(t, ctx, pool)
	return cfg, pool
}

func loadSettingsFixtures(t testing.TB, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	const fixtures = `
 CREATE TEMP VIEW users AS SELECT 9::bigint id,
 'PRIVATE'::text display_name, 'PRIVATE@example.invalid' email,
 'PRIVATE' username,NULL::text password_hash,false google_auto_link_allowed,now() email_verified_at,now() created_at,now() updated_at;
 CREATE TEMP TABLE user_sessions AS SELECT 5::bigint id,9::bigint user_id,NULL::bytea token_hash,'password' auth_method,
 'PRIVATE' user_agent,'normal' session_mode,600 idle_timeout_seconds,now() authenticated_at,now() last_seen_at,
 now()+interval '1 hour' idle_expires_at, now()+interval '1 hour' expires_at,NULL::timestamptz revoked_at,'' revoke_reason,now() created_at;
 CREATE TEMP TABLE browser_contexts(context_hash bytea,session_id bigint);
 CREATE TEMP TABLE workspaces AS SELECT 42::bigint id,'PRIVATE' name,'team' kind,'' tagline,'blue' logo_color,NULL::bigint owner_user_id,7::bigint owner_team_id;
 CREATE TEMP TABLE teams AS SELECT 7::bigint id,9::bigint owner_user_id;
 CREATE TEMP TABLE team_members(team_id bigint,user_id bigint,role text);
 CREATE TEMP TABLE workspace_session_grants(workspace_id bigint,session_id bigint,revoked_at timestamptz,expires_at timestamptz);
 `
	if _, err := pool.Exec(ctx, fixtures); err != nil {
		t.Fatal(err)
	}
	token, browser := strings.Repeat("A", 43), strings.Repeat("B", 42)+"A"
	hash, _ := tokenHash(token)
	browserHash, _ := tokenHash(browser)
	if _, err := pool.Exec(ctx, "UPDATE pg_temp.user_sessions SET token_hash=$1", hash); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO pg_temp.browser_contexts VALUES ($1,5)", browserHash); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceDatabaseLoggerPostgres(t *testing.T) {
	var out bytes.Buffer
	tracer, stop := testDBLogger(t, &out, "debug", 20*time.Millisecond)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cfg, pool := settingsTestPool(t, ctx, tracer)
	// Only the slow-query test needs to delay GetSessionUser.
	if _, err := pool.Exec(ctx, `
		ALTER VIEW pg_temp.users RENAME TO fixture_users;
		CREATE TEMP VIEW users AS SELECT u.* FROM pg_temp.fixture_users u CROSS JOIN pg_sleep(0.04)`); err != nil {
		t.Fatal(err)
	}
	a := &authService{store: db.NewStore(pool), timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	live := newRouter(a, http.NotFound)
	parallel := http.NewServeMux()
	parallel.Handle("GET /api/v1/me/workspaces/{id}/settings", a.parallelWorkspaceSettings())
	request := func(handler http.Handler, id string, want int) string {
		t.Helper()
		req := settingsWriteRequest(t, "http://localhost").WithContext(ctx)
		req.URL.Path = "/api/v1/me/workspaces/" + id + "/settings"
		w := httptest.NewRecorder()
		ingress(cfg, httpLoggers{}, handler).ServeHTTP(w, req)
		rid := w.Header().Get("X-Request-ID")
		if w.Code != want || len(rid) != 32 {
			t.Fatalf("status=%d, want %d", w.Code, want)
		}
		return rid
	}
	ok := request(live, "42", 200)
	missing := request(live, "43", 404)
	alt := request(parallel, "42", 200)
	if _, err := pool.Exec(ctx, "SELECT 'PRIVATE'::integer"); err == nil {
		t.Fatal("expected database failure")
	}
	pool.Close()
	if !stop() {
		t.Fatal("drain timeout")
	}
	got := out.String()
	if strings.Contains(got, "PRIVATE") || strings.Contains(got, strings.Repeat("A", 43)) || strings.Contains(got, "SELECT") {
		t.Fatal("sensitive data in db log")
	}
	for _, rid := range []string{ok, missing, alt} {
		var ops []string
		for line := range strings.Lines(got) {
			if !strings.Contains(line, "request_id="+rid) {
				continue
			}
			if strings.Contains(line, " operation=pool_hold ") {
				if !strings.Contains(line, " caller=ExecTx ") {
					t.Fatal("duplicate session hold warning", line)
				}
				continue
			}
			if !strings.Contains(line, "outcome=completed") {
				t.Fatal(line)
			}
			_, value, _ := strings.Cut(line, "operation=")
			op, _, _ := strings.Cut(value, " ")
			if op == "pool_acquire" {
				continue // The sequence below covers statements only.
			}
			if op == "GetSessionUser" {
				if !strings.Contains(line, " hold_us=") {
					t.Fatal("missing QueryRow hold duration", line)
				}
				t.Log(strings.TrimSpace(line))
			}
			ops = append(ops, op)
		}
		want := "GetBoundBrowserSession GetSessionUser begin SerializeIdentityChange SerializeIdentityChange GetActiveSession GetWorkspaceTeamID "
		if rid == missing {
			want += "rollback"
		} else {
			want += "LockTeam LockWorkspace GetWorkspaceRole GetWorkspaceKind GetWorkspaceView GetActiveWorkspaceGrantDeadline commit"
		}
		t.Log(strings.Join(ops, " "))
		if strings.Join(ops, " ") != want {
			t.Fatalf("expected %s", want)
		}
	}
	if strings.Count(got, "[W] operation=GetSessionUser outcome=completed slow=true") != 3 || !strings.Contains(got, "[E] operation=other outcome=failed") {
		t.Fatal("missing slow or failed operation")
	}
}

func TestDatabaseLoggerHoldCleanupPostgres(t *testing.T) {
	var out bytes.Buffer
	tracer, stop := testDBLogger(t, &out, "warn", time.Hour)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	_, pool := settingsTestPool(t, ctx, tracer)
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

// Close only this test's connection after PostgreSQL rejected the query,
// before control returns to ExecTx. No application DB logger is installed.
type closeOnViewError struct {
	pid            uint32
	rollbackFailed bool
}

type testOperationKey struct{}

func (*closeOnViewError) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, testOperationKey{}, db.QueryName(data.SQL))
}

func (probe *closeOnViewError) TraceQueryEnd(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryEndData) {
	switch ctx.Value(testOperationKey{}) {
	case "GetWorkspaceView":
		var pgErr *pgconn.PgError
		if errors.As(data.Err, &pgErr) && pgErr.Code == "42703" && conn.Close(ctx) == nil {
			probe.pid = conn.PgConn().PID()
		}
	case "rollback":
		probe.rollbackFailed = conn.IsClosed() && data.Err != nil
	}
}

func TestWorkspaceRollbackFailurePostgres(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	probe := &closeOnViewError{}
	cfg, pool := settingsTestPool(t, ctx, probe)
	if _, err := pool.Exec(ctx, "ALTER TABLE pg_temp.workspaces RENAME COLUMN logo_color TO private_marker"); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	writer := log.NewEventWriterBase("default", "memory", log.WriterMode{Level: log.ERROR})
	writer.OutputWriteCloser = util.NopCloser{Writer: &out}
	stop := log.StartDefault(writer)
	defer stop()
	a := &authService{store: db.NewStore(pool), timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	w := httptest.NewRecorder()
	req := settingsWriteRequest(t, "http://localhost").WithContext(ctx)
	ingress(cfg, httpLoggers{}, newRouter(a, http.NotFound)).ServeHTTP(w, req)
	if w.Code != 500 || w.Body.String() != "{\"status\":\"internal_error\"}\n" {
		t.Fatal("unexpected error response")
	}
	var pid uint32
	if err := pool.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&pid); err != nil {
		t.Fatal(err)
	}
	if !probe.rollbackFailed || probe.pid == 0 || pid == probe.pid {
		t.Fatal("expected rollback on closed connection and a new backend")
	}
	if !stop() {
		t.Fatal("drain timeout")
	}
	id, got := w.Header().Get("X-Request-ID"), out.String()
	if len(id) != 32 || strings.Count(got, "request_id="+id) != 2 ||
		strings.Count(got, "[E] PostgreSQL transaction rollback failed") != 1 ||
		strings.Count(got, "[E] auth request_id="+id) != 1 ||
		strings.Count(got, "SQLSTATE 42703") != 1 || strings.Contains(got, "logo_color") || strings.Contains(got, "PRIVATE") {
		t.Fatal("expected separate sanitized cleanup and query errors with the same ID")
	}
}
