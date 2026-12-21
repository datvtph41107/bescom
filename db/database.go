package database

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"syscall"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Open validates all endpoints and pings the pool before returning ownership to the caller.
func Open(
	ctx context.Context,
	urlString, environment string,
	connectTimeout time.Duration,
	tracer pgx.QueryTracer,
) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(urlString)
	if err != nil {
		return nil, errors.New("invalid DATABASE_URL")
	}
	if environment == "dev" || environment == "production" {
		u, parseErr := url.Parse(urlString)
		secureEndpoint := func(host string, tlsConfig *tls.Config) bool {
			if host == "localhost" || net.ParseIP(host).IsLoopback() {
				return true
			}
			return parseErr == nil && u.Query().Get("sslmode") == "verify-full" &&
				tlsConfig != nil && !tlsConfig.InsecureSkipVerify && tlsConfig.ServerName == host
		}
		conn := poolConfig.ConnConfig
		if !secureEndpoint(conn.Host, conn.TLSConfig) {
			return nil, errors.New("remote deployed PostgreSQL requires sslmode=verify-full")
		}
		// pgx may try additional hosts or TLS fallback configurations.
		// Validate each candidate before any connection can be attempted.
		for _, fallback := range conn.Fallbacks {
			if fallback == nil || !secureEndpoint(fallback.Host, fallback.TLSConfig) {
				return nil, errors.New("remote deployed PostgreSQL fallback requires sslmode=verify-full")
			}
		}
	}
	poolConfig.ConnConfig.Tracer = tracer
	poolConfig.ConnConfig.ConnectTimeout = connectTimeout

	ctx, cancel := context.WithTimeout(
		ctx,
		connectTimeout,
	)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf(
			"create PostgreSQL pool: %w",
			SafeError(err),
		)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()

		return nil, fmt.Errorf(
			"ping PostgreSQL: %w",
			SafeError(err),
		)
	}

	return pool, nil
}

// SafeError supplies a fixed fallback when no safe diagnostic is available.
func SafeError(err error) error {
	if safe := KnownOperationError(err); safe != nil {
		return safe
	}
	return errors.New("database operation failed; check connection configuration and PostgreSQL logs")
}

var sqlStatePattern = regexp.MustCompile(`^[0-9A-Z]{5}$`)

// Only return fixed diagnostics or a well-formed SQLSTATE. A request can
// fail outside PostgreSQL, so let the caller choose the fallback.
func KnownOperationError(err error) error {
	if errors.Is(err, pgx.ErrTxCommitRollback) {
		return errors.New("PostgreSQL commit rolled back")
	}
	safe := knownDatabaseCause(err)
	var begin *db.BeginError
	if errors.As(err, &begin) && begin != nil {
		if safe == nil {
			return errors.New(begin.Error())
		}
		return fmt.Errorf("%s: %w", begin.Error(), safe)
	}
	var commit *db.CommitError
	if !errors.As(err, &commit) {
		return safe
	}
	if safe == nil {
		return errors.New("PostgreSQL commit outcome unknown")
	}
	if commitOutcomeUnknown(err) {
		return fmt.Errorf("PostgreSQL commit outcome unknown (%w)", safe)
	}
	return fmt.Errorf("commit: %w", safe)
}

// Without a definitive server response, COMMIT might have taken effect.
func commitOutcomeUnknown(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr == nil || !sqlStatePattern.MatchString(pgErr.Code) {
		return true
	}
	return unknownSQLState(pgErr.Code)
}

// Transaction resolution unknown or statement completion unknown.
func unknownSQLState(code string) bool {
	return code == "08007" || code == "40003"
}

func knownDatabaseCause(err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded

	case errors.Is(err, context.Canceled):
		return context.Canceled

	case errors.Is(err, syscall.ECONNREFUSED):
		return errors.New("connection refused")
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr != nil && sqlStatePattern.MatchString(pgErr.Code) {
		if unknownSQLState(pgErr.Code) {
			return fmt.Errorf("SQLSTATE %s", pgErr.Code)
		}
		if pgErr.Code == "42703" {
			return errors.New("PostgreSQL undefined column (SQLSTATE 42703); check migration version and generated query")
		}
		return fmt.Errorf(
			"PostgreSQL rejected operation (SQLSTATE %s)",
			pgErr.Code,
		)
	}

	return nil
}

// Match a specific uniqueness invariant, not every integrity failure.
// PostgreSQL details can contain personal data; never return them to clients.
func ViolatesUniqueConstraint(err error, name string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == name
}
