package cmd

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/routers"

	"github.com/urfave/cli/v3"
)

func newWebCommand() *cli.Command {
	return &cli.Command{
		Name:   "web",
		Usage:  "Start the local HTTP server",
		Action: runWeb,
	}
}

func runWeb(_ context.Context, c *cli.Command) error {
	if c.Args().Present() {
		return fmt.Errorf("unexpected argument %q", c.Args().First())
	}

	cfg, err := setting.Load("conf/app.ini")
	if err != nil {
		return err
	}

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(cfg.HTTPPort))
	webRoutes := routers.NormalRoutes(c.Root().Version)
	return listen(addr, webRoutes)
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
