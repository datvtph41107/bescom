package cmd

import (
	"context"
	"errors"
	"strings"

	"github.com/urfave/cli/v3"
)

func newWebCommand() *cli.Command {
	return &cli.Command{Name: "web", Action: runWeb, OnUsageError: usageError}
}

func runWeb(ctx context.Context, c *cli.Command) error {
	if c.Args().Present() {
		return errors.New("unknown command")
	}
	path := c.String("config")
	if c.IsSet("config") && strings.TrimSpace(path) == "" {
		return errors.New("--config cannot be empty")
	}
	return serveWeb(ctx, path)
}
