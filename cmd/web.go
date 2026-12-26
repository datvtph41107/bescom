package cmd

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/routers"

	"github.com/urfave/cli/v3"
)

func newWebCommand() *cli.Command {
	return &cli.Command{
		Name:         "web",
		Usage:        "Start the local HTTP server",
		OnUsageError: usageError,
		Action:       runWeb,
	}
}

func runWeb(_ context.Context, c *cli.Command) error {
	if c.Args().Present() {
		return fmt.Errorf("unexpected argument %q", c.Args().First())
	}

	cfg, err := setting.Load()
	if err != nil {
		return err
	}

	webRoutes := routers.NormalRoutes(c.Root().Version)
	return listen(cfg.Server.ListenAddr(), webRoutes)
}

func listen(addr string, handler http.Handler) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}

	fmt.Printf("Listening on http://%s\n", listener.Addr())
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return server.Serve(listener)
}
