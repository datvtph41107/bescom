// Package dbtest gives each test its own PostgreSQL schema.
package dbtest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// URL returns the URL of a new schema with every migration applied. It skips the
// test when BESCOM_TEST_DATABASE_URL is not set.
func URL(t *testing.T) string {
	t.Helper()
	url := EmptyURL(t)
	conn := Connect(t, url)
	for _, file := range Migrations(t, "up") {
		Apply(t, conn, file)
	}
	return url
}

// EmptyURL is URL without the migrations. The schema is dropped after the test.
func EmptyURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("BESCOM_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("BESCOM_TEST_DATABASE_URL is not set")
	}
	conn := Connect(t, url)
	schema := fmt.Sprintf("bescom_test_%d", time.Now().UnixNano())
	if _, err := conn.Exec(t.Context(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := conn.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	separator := "?"
	if strings.Contains(url, "?") {
		separator = "&"
	}
	return url + separator + "search_path=" + schema
}

func Connect(t *testing.T, url string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}

// Migrations lists the files in the order golang-migrate runs them.
func Migrations(t *testing.T, direction string) []string {
	t.Helper()
	_, self, _, _ := runtime.Caller(0)
	files, err := filepath.Glob(filepath.Join(filepath.Dir(self), "../migrations/*."+direction+".sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no %s migrations: %v", direction, err)
	}
	if direction == "down" {
		slices.Reverse(files)
	}
	return files
}

func Apply(t *testing.T, conn *pgx.Conn, file string) {
	t.Helper()
	sql, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(t.Context(), string(sql)); err != nil {
		t.Fatalf("%s: %v", filepath.Base(file), err)
	}
}
