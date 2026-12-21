package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"github.com/datvtph41107/bescom/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The binary's schema contract comes from the migration files it was built with.
// Do not run migrations automatically from an HTTP process.
//go:embed db/migrations/*.sql
var schemaFiles embed.FS

func expectedSchemaVersion() (int64, error) {
	entries, err := fs.ReadDir(schemaFiles, "db/migrations")
	if err != nil {
		return 0, err
	}
	up := make(map[int64]string)
	down := make(map[int64]string)
	var latest int64
	for _, entry := range entries {
		file := entry.Name()
		stem, ok := strings.CutSuffix(file, ".up.sql")
		direction := up
		if !ok {
			stem, ok = strings.CutSuffix(file, ".down.sql")
			direction = down
		}
		if !ok || entry.IsDir() {
			return 0, fmt.Errorf("invalid migration filename: %s", file)
		}
		prefix, name, ok := strings.Cut(stem, "_")
		version, err := strconv.ParseInt(prefix, 10, 64)
		if !ok || name == "" || err != nil || version <= 0 || prefix != fmt.Sprintf("%06d", version) {
			return 0, fmt.Errorf("invalid migration filename: %s", file)
		}
		if _, exists := direction[version]; exists {
			return 0, fmt.Errorf("duplicate migration version: %s", file)
		}
		direction[version] = stem
		if version > latest {
			latest = version
		}
	}
	if latest == 0 || len(up) == 0 {
		return 0, fmt.Errorf("no schema migrations embedded")
	}
	for version := int64(1); version <= latest; version++ {
		if _, ok := up[version]; !ok {
			return 0, fmt.Errorf("missing migration version %06d", version)
		}
	}
	for version, stem := range up {
		if down[version] != stem {
			return 0, fmt.Errorf("missing or mismatched down migration: %s", stem)
		}
	}
	for version, stem := range down {
		if up[version] != stem {
			return 0, fmt.Errorf("missing or mismatched up migration: %s", stem)
		}
	}
	return latest, nil
}

func verifySchema(ctx context.Context, pool *pgxpool.Pool, expected int64) error {
	var count, version int64
	var dirty bool
	// A migration state must contain exactly one row, not merely a
	// matching first row. Read the complete state in one statement.
	if err := pool.QueryRow(ctx, `
		SELECT count(*), COALESCE(min(version), 0), COALESCE(bool_or(dirty), true)
		FROM public.schema_migrations
	`).Scan(&count, &version, &dirty); err != nil {
		return fmt.Errorf("read schema migration state (expected version %d): %w", expected, database.SafeError(err))
	}
	if count != 1 {
		return fmt.Errorf("invalid schema migration state: expected one row, got %d", count)
	}
	if dirty || version != expected {
		return fmt.Errorf("schema incompatible: expected=%d actual=%d dirty=%t; inspect migration state before starting", expected, version, dirty)
	}
	// The fresh baseline reuses old version numbers. Derive table names
	// from the embedded create migrations rather than maintaining a second
	// table registry. Only inspect this application's tables.
	paths, err := fs.Glob(schemaFiles, "db/migrations/*_create_*.up.sql")
	if err != nil || len(paths) == 0 {
		return fmt.Errorf("cannot enumerate foundation tables")
	}
	tables := make([]string, 0, len(paths))
	for _, path := range paths {
		_, name, _ := strings.Cut(path, "_create_")
		tables = append(tables, strings.TrimSuffix(name, ".up.sql"))
	}

	var canonical bool
	if err := pool.QueryRow(ctx, `
		WITH expected AS (
			SELECT to_regclass('public.' || name) AS rel
			FROM unnest($1::text[]) AS t(name)
		)
		SELECT NOT EXISTS (SELECT 1 FROM expected WHERE rel IS NULL)
		   AND NOT EXISTS (
		       SELECT 1 FROM pg_constraint c JOIN expected e ON e.rel=c.conrelid
		       WHERE c.contype IN ('f','c','u','x')
		   )
		   AND NOT EXISTS (
		       SELECT 1 FROM pg_index i JOIN expected e ON e.rel=i.indrelid
		       WHERE i.indisunique AND NOT i.indisprimary
		   )
		   AND to_regclass('public.workspace_members') IS NULL
		   AND to_regclass('public.workspace_invitations') IS NULL
	`, tables).Scan(&canonical); err != nil {
		return fmt.Errorf("verify canonical schema: %w", database.SafeError(err))
	}
	if !canonical {
		return fmt.Errorf("schema history incompatible: foundation tables or integrity rules differ; use a fresh database or matching historical source")
	}
	return nil
}
