package cmd

import (
	"context"
	"fmt"

	"github.com/datvtph41107/bescom/api"
	database "github.com/datvtph41107/bescom/db"
	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/jackc/pgx/v5"
)

// serveAPI owns the pool and the workers that depend on it.
func serveAPI(ctx context.Context, cfg setting.WebConfig, logs api.HTTPLoggers, tracer pgx.QueryTracer) error {
	expected, err := database.ExpectedSchemaVersion()
	if err != nil {
		return err
	}

	log.Debug("Opening PostgreSQL connection pool")
	pool, err := database.Open(ctx, cfg.DatabaseURL, cfg.Environment, cfg.DBConnectTimeout, tracer)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	defer func() {
		pool.Close()
		log.Info("PostgreSQL pool closed")
	}()

	log.Info("PostgreSQL connection verified")

	schemaCtx, cancelSchema := context.WithTimeout(ctx, cfg.DBQueryTimeout)
	err = database.VerifySchema(schemaCtx, pool, expected)
	cancelSchema()
	if err != nil {
		return err
	}
	log.Info("PostgreSQL schema verified: version=%d", expected)

	store := db.NewStore(pool)
	checkSchema := func(ctx context.Context) error { return database.VerifySchema(ctx, pool, expected) }
	handler, err := api.NewHandler(store, api.Config{
		Environment:           cfg.Environment,
		TrustedProxyIP:        cfg.TrustedProxyIP,
		FrontendURL:           cfg.FrontendURL,
		DBQueryTimeout:        cfg.DBQueryTimeout,
		PasswordBlocklistFile: cfg.PasswordBlocklistFile,
		AuthKey:               cfg.AuthKey,
		SMTP:                  cfg.SMTP,
		Google:                cfg.Google,
	}, logs, checkSchema)
	if err != nil {
		return fmt.Errorf("initialize authentication: %w", err)
	}

	if ctx.Err() != nil {
		return nil
	}
	server := newHTTPServer(setting.Server.ListenAddr(), handler, cfg)
	listener, err := listen(ctx, server.Addr)
	if err != nil {
		return err
	}

	// Workers live through HTTP drain. Stop them before the pool closes.
	workers, cancel := context.WithCancel(context.Background())
	stopDetector := logs.StartSlowDetector(workers, setting.Log.Router.SlowThreshold)
	done := make(chan struct{})
	go func() {
		defer close(done)
		runRetentionCleanup(workers, store, cfg.DBQueryTimeout)
	}()
	defer func() {
		cancel()
		stopDetector()
		<-done
	}()
	return serveHTTP(ctx, server, listener, cfg.ShutdownTimeout)
}
