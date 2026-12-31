package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const connectTimeout = 5 * time.Second

// Engine runs queries. Both the pool and a pgx transaction satisfy it.
type Engine interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Open connects before the server accepts requests. The caller closes the pool
// after the server has drained.
func Open(ctx context.Context) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(setting.Database.URL)
	if err != nil {
		// The parse error can quote part of the URL, which holds the password.
		return nil, errors.New("invalid URL in [database]")
	}
	cfg.ConnConfig.Tracer = &queryTracer{
		logger: log.GetLogger("database"),
		logSQL: setting.Database.LogSQL,
		slow:   setting.Database.SlowQueryThreshold,
	}

	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect database: %w", err)
	}
	return pool, nil
}
