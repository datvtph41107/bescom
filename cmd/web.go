package cmd

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/datvtph41107/bescom/models/db"
	"github.com/datvtph41107/bescom/modules/graceful"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/routers"

	"github.com/urfave/cli/v3"
)

func newWebCommand() *cli.Command {
	return &cli.Command{
		Name:         "web",
		Usage:        "Start the local HTTP server",
		OnUsageError: usageError,
		ArgValidator: rejectWebArgs,
		Before:       prepareWeb,
		Action:       runWeb,
	}
}

// The default web command also receives unknown subcommand names.
func rejectWebArgs(_ context.Context, c *cli.Command) error {
	if c.Args().Present() {
		return fmt.Errorf("unexpected argument %q", c.Args().First())
	}
	return nil
}

func prepareWeb(ctx context.Context, _ *cli.Command) (context.Context, error) {
	return ctx, setting.Load()
}

func runWeb(ctx context.Context, c *cli.Command) error {
	// A nil interface, not a nil pool, tells the router that there is no database.
	var engine db.Engine
	if setting.Database.URL != "" {
		pool, err := db.Open(ctx)
		if err != nil {
			return err
		}
		// Runs after listen has drained the requests that still use connections.
		defer pool.Close()
		log.Info("Connected to the database")
		engine = pool
	}

	webRoutes := routers.NormalRoutes(c.Root().Version, engine)
	return listen(ctx, webRoutes)
}

func listen(ctx context.Context, handler http.Handler) error {
	addr := net.JoinHostPort(setting.HTTPAddr, setting.HTTPPort)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}

	log.Info("Listening on http://%s", listener.Addr())

	if err := graceful.ServeHTTP(ctx, listener, handler); err != nil {
		return err
	}
	log.Info("HTTP server stopped")
	return nil
}
