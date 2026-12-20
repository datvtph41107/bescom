package main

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

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/web/routing"
)

var errLogDrainTimeout = errors.New("default logger drain timed out")

func main() {
	if err := run(); err != nil {
		// Cleanup is complete. Don't write back to a stream that stalled
		// the worker. Even the first bootstrap write may block on a full pipe.
		if !errors.Is(err, errLogDrainTimeout) {
			time.AfterFunc(2*time.Second, func() { os.Exit(1) })
			log.Error("application failed: %v", err)
		}
		os.Exit(1)
	}
}

// StartDefault owns the manager and drains all named loggers at shutdown.
func startHTTPLoggers(cfg setting.LogConfig) httpLoggers {
	// Keep rejections visible at LOG_LEVEL=error, independent of router/access.
	// A burst of rejected requests must not consume the application error queue.
	security := log.GetLogger("security")
	security.ReplaceAllWriters(log.NewEventWriterConsole("security", log.WriterMode{
		Level:        log.WARN,
		Flags:        log.FlagsFromBits(log.Ldate | log.Ltime | log.LUTC | log.Llevelinitial),
		WriterOption: log.WriterConsoleOption{Stderr: true},
	}))
	logs := httpLoggers{security: security}
	if cfg.Router.Writer != nil {
		logs.requests = &routing.LoggerRequestManager{}
		router := log.GetLogger("router")
		router.ReplaceAllWriters(cfg.Router.Writer)
		logs.router = routing.LogPrinter(router, cfg.Router.SlowThreshold)
	}
	if cfg.Access != nil {
		logs.access = log.GetLogger("access")
		logs.access.ReplaceAllWriters(cfg.Access)
	}
	return logs
}

func run() (runErr error) {
	if len(os.Args) > 1 {
		return errors.New("unknown command")
	}

	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if cfg.Environment == "production" {
		return errors.New("canonical development schema is not approved for production; restore production integrity requirements first")
	}

	logCfg, err := setting.LoadLogConfig("conf/app.ini", cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("load logging: %w", err)
	}

	// Register first so deferred HTTP, retention and database cleanup can still log.
	stopLogging := log.StartDefault(log.NewEventWriterConsole("console-stderr", log.WriterMode{
		Level:        cfg.LogLevel,
		Colorize:     log.CanColorStderr,
		WriterOption: log.WriterConsoleOption{Stderr: true},
	}))
	defer func() {
		// A logging timeout alone must not turn a graceful stop into a failure.
		if !stopLogging() && runErr != nil {
			runErr = errors.Join(runErr, errLogDrainTimeout)
		}
	}()

	cfg.RouterSlowThreshold = logCfg.Router.SlowThreshold
	logs := startHTTPLoggers(logCfg)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	expected, err := expectedSchemaVersion()
	if err != nil {
		return err
	}

	log.Debug("Opening PostgreSQL connection pool")
	pool, err := openDatabase(ctx, cfg, startDatabaseLogger(logCfg.Database))
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	defer func() {
		pool.Close()
		log.Info("PostgreSQL pool closed")
	}()

	log.Info("PostgreSQL connection verified")

	schemaCtx, cancelSchema := context.WithTimeout(ctx, cfg.DBQueryTimeout)
	err = verifySchema(schemaCtx, pool, expected)
	cancelSchema()
	if err != nil {
		return err
	}
	log.Info("PostgreSQL schema verified: version=%d", expected)

	store := db.NewStore(pool)
	auth, err := newAuth(store, cfg)
	if err != nil {
		return fmt.Errorf("initialize authentication: %w", err)
	}

	server := &http.Server{
		Addr: cfg.Addr,
		Handler: ingress(cfg, logs, newRouter(
			auth,
			readyHandler(pool, cfg.DBQueryTimeout),
		)),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      cfg.SMTP.Timeout + httpWriteAllowance,
	}

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}
	defer listener.Close()

	// One detector per HTTP server. Join it on every exit before draining writers.
	if logs.requests != nil {
		stopDetector := logs.requests.StartSlowQueryDetector(ctx, cfg.RouterSlowThreshold, logs.logSlowRequest)
		defer stopDetector()
	}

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
