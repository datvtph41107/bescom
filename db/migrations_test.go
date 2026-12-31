package db_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/db/dbtest"
)

// sqlc reads migrations in text order and golang-migrate in number order. Six
// digits without a gap keep both orders the same.
func TestMigrationNames(t *testing.T) {
	up, down := dbtest.Migrations(t, "up"), dbtest.Migrations(t, "down")
	if len(up) != len(down) {
		t.Fatalf("%d up and %d down migrations", len(up), len(down))
	}
	for i, file := range up {
		name := filepath.Base(file)
		if want := fmt.Sprintf("%06d_", i+1); !strings.HasPrefix(name, want) {
			t.Errorf("%s: want prefix %s", name, want)
		}
		pair := strings.TrimSuffix(file, ".up.sql") + ".down.sql"
		if down[len(down)-1-i] != pair {
			t.Errorf("%s has no matching down migration", name)
		}
	}
}

func TestMigrationsAreReversible(t *testing.T) {
	conn := dbtest.Connect(t, dbtest.EmptyURL(t))
	for _, direction := range []string{"up", "down", "up"} {
		for _, file := range dbtest.Migrations(t, direction) {
			dbtest.Apply(t, conn, file)
		}
		var left int
		err := conn.QueryRow(t.Context(), "SELECT count(*) FROM pg_class WHERE relnamespace = current_schema()::regnamespace").Scan(&left)
		if err != nil {
			t.Fatal(err)
		}
		if direction == "down" && left != 0 {
			t.Fatalf("down migrations leave %d objects", left)
		}
	}
}
