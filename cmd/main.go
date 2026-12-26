package cmd

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func NewMainApp(version string) *cli.Command {
	web := newWebCommand()
	return &cli.Command{
		Name:           "bescom",
		Usage:          "BESCOM",
		Version:        version,
		DefaultCommand: web.Name,
		OnUsageError:   usageError,
		Commands:       []*cli.Command{web},
	}
}

// Return the diagnostic to RunMainApp so only one place writes to stderr.
func usageError(_ context.Context, _ *cli.Command, err error, _ bool) error {
	return fmt.Errorf("Incorrect Usage: %w", err)
}

func RunMainApp(app *cli.Command, args ...string) int {
	if err := app.Run(context.Background(), args); err != nil {
		fmt.Fprintln(app.ErrWriter, err)
		return 1
	}
	return 0
}
