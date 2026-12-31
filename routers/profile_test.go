package routers

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/datvtph41107/bescom/db"
	"github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"

	"github.com/jackc/pgx/v5"
)

// openTestDatabase applies the migrations that the profile needs in a throwaway schema.
func openTestDatabase(t *testing.T) *db.Store {
	t.Helper()
	url := os.Getenv("BESCOM_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("BESCOM_TEST_DATABASE_URL is not set")
	}
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("bescom_test_%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = conn.Close(context.Background())
	})
	setup := []string{"CREATE SCHEMA " + schema, "SET search_path TO " + schema}
	for _, name := range []string{"000001_create_users", "000002_create_user_profiles"} {
		sql, err := os.ReadFile("../db/migrations/" + name + ".up.sql")
		if err != nil {
			t.Fatal(err)
		}
		setup = append(setup, string(sql))
	}
	setup = append(setup, `
		INSERT INTO users (display_name, email, username, email_verified_at) VALUES
			('Lan', 'lan@example.test', 'lan', now()), ('Private', 'p@example.test', 'hidden', now()), ('New', 'n@example.test', 'unverified', NULL);
		INSERT INTO user_profiles (user_id, occupation, is_public, bio)
			SELECT id, 'learner', username <> 'hidden', 'Hello' FROM users`)
	for _, sql := range setup {
		if _, err := conn.Exec(t.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}

	old := setting.Database
	t.Cleanup(func() { setting.Database = old })
	separator := "?"
	if strings.Contains(url, "?") {
		separator = "&"
	}
	setting.Database.URL = url + separator + "search_path=" + schema
	setting.Database.QueryTimeout = 10 * time.Second
	setting.Database.LogSQL, setting.Database.SlowQueryThreshold = true, time.Minute
	pool, err := db.Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return db.NewStore(pool)
}

func TestPublicProfile(t *testing.T) {
	var sqlLog bytes.Buffer
	logger := log.GetLogger("database")
	logger.ReplaceAllWriters(log.EventWriter{Mode: log.WriterMode{Level: log.INFO}, Output: &sqlLog})
	t.Cleanup(func() { logger.ReplaceAllWriters() })
	router := NormalRoutes("test", openTestDatabase(t))

	const missing = `{"message":"resource does not exist"}`
	for _, tc := range []struct {
		username string
		status   int
		body     string
		queries  int
	}{
		{"Lan", 200, `{"username":"lan","displayName":"Lan","bio":"Hello","website":"","twitterUsername":"","githubUsername":""}`, 1},
		{"nobody", 404, missing, 1},
		{"hidden", 404, missing, 1},
		{"unverified", 404, missing, 1},
		{"no", 404, missing, 0},
	} {
		sqlLog.Reset()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profiles/"+tc.username, nil))
		if body := strings.TrimSpace(rec.Body.String()); rec.Code != tc.status || body != tc.body {
			t.Errorf("%s: status=%d body=%s", tc.username, rec.Code, body)
		}
		if got := strings.Count(sqlLog.String(), "[SQL] "); got != tc.queries || strings.Contains(sqlLog.String(), tc.username) {
			t.Errorf("%s: database log %q", tc.username, sqlLog.String())
		}
	}
}

func TestDatabaseRoutesNeedAStore(t *testing.T) {
	rec := httptest.NewRecorder()
	NormalRoutes("test", nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profiles/lan", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

// blockedEngine stands for an exhausted pool or a locked table.
type blockedDB struct{ sqlc.DBTX }

type blockedRow struct{ ctx context.Context }

func (r blockedRow) Scan(...any) error {
	<-r.ctx.Done()
	return r.ctx.Err()
}

func (blockedDB) QueryRow(ctx context.Context, _ string, _ ...any) pgx.Row { return blockedRow{ctx} }

func TestDatabaseRouteHasDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		old := setting.Database
		defer func() { setting.Database = old }()
		setting.Database.QueryTimeout = 2 * time.Second

		start := time.Now()
		rec := httptest.NewRecorder()
		NormalRoutes("test", &db.Store{Queries: sqlc.New(blockedDB{})}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profiles/lan", nil))
		if rec.Code != http.StatusInternalServerError || time.Since(start) != 2*time.Second {
			t.Fatalf("status=%d after %v", rec.Code, time.Since(start))
		}
	})
}
