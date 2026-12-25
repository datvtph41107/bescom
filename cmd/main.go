package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

func NewMainApp(version string) *cli.Command {
	web := newWebCommand()
	return &cli.Command{
		Name:           "bescom",
		Usage:          "BESCOM",
		Version:        version,
		DefaultCommand: web.Name,
		Commands:       []*cli.Command{web},
	}
}

func RunMainApp(app *cli.Command, args ...string) int {
	if err := app.Run(context.Background(), args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
