package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/datvtph41107/bescom/api"
	database "github.com/datvtph41107/bescom/db"
	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
)

var ErrLogDrainTimeout = errors.New("logger drain timed out")

func serveWeb(parent context.Context, configFile string) (runErr error) {
	cfg, err := setting.LoadWebConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if cfg.Environment == "production" {
		return errors.New("canonical development schema is not approved for production; restore production integrity requirements first")
	}

	logCfg, err := setting.ResolveLogConfig(configFile, cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("load logging: %w", err)
	}

	// Register first so database and HTTP cleanup can still log.
	stopLogging := log.StartDefault(log.NewEventWriterConsole("console-stderr", log.WriterMode{
		Level:        cfg.LogLevel,
		Colorize:     log.CanColorStderr,
		WriterOption: log.WriterConsoleOption{Stderr: true},
	}))
	defer func() {
		// A logging timeout alone must not turn a graceful stop into a failure.
		if !stopLogging() && runErr != nil {
			runErr = errors.Join(runErr, ErrLogDrainTimeout)
		}
	}()

	log.Info("BESCOM version: %s%s, initialized_at=%s", setting.AppVer, setting.AppBuiltWith, setting.AppStartTime.Format(time.RFC3339))

	log.Info("Config loaded: env=%s env_file=%q log_ini=%q level=%s", cfg.Environment, cfg.EnvFile, logCfg.Path, cfg.LogLevel.String())

	logs := api.StartHTTPLoggers(logCfg)

	ctx, stop := signal.NotifyContext(
		parent,
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	expected, err := database.ExpectedSchemaVersion()
	if err != nil {
		return err
	}

	log.Debug("Opening PostgreSQL connection pool")
	tracer := database.StartLogger(logCfg.Database)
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

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      cfg.WriteTimeout,
	}

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}
	defer listener.Close()

	// One detector per HTTP server. Join it on every exit before draining writers.
	stopDetector := logs.StartSlowDetector(ctx, logCfg.Router.SlowThreshold)
	defer stopDetector()

	retentionCtx, stopRetention := context.WithCancel(ctx)
	retentionDone := make(chan struct{})
	go func() {
		defer close(retentionDone)
		runRetentionCleanup(retentionCtx, store, cfg.DBQueryTimeout)
	}()
	defer func() {
		stopRetention()
		<-retentionDone
	}()
	defer server.Close()

	log.Info(
		"HTTP listener ready: environment=%s addr=%s read_header_timeout=%s idle_timeout=%s shutdown_timeout=%s",
		cfg.Environment,
		listener.Addr(),
		cfg.ReadHeaderTimeout,
		cfg.IdleTimeout,
		cfg.ShutdownTimeout,
	)

	serveErr := make(chan error, 1)

	go func() {
		serveErr <- server.Serve(listener)
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve HTTP: %w", err)

	case <-ctx.Done():
		stop()
	}

	log.Info("shutdown requested; draining HTTP requests")

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		cfg.ShutdownTimeout,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf(
			"shutdown HTTP: %w",
			errors.Join(err, server.Close()),
		)
	}

	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}

	log.Info("HTTP server stopped gracefully")

	return nil
}
