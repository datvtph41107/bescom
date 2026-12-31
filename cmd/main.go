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
		// Let RunMainApp report command errors and release signals before main exits.
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
	}
}

func usageError(_ context.Context, _ *cli.Command, err error, _ bool) error {
	return fmt.Errorf("Incorrect Usage: %w", err)
}

func RunMainApp(app *cli.Command, args ...string) int {
	ctx, stop := installSignals()
	defer stop()
	// The first signal asks the process to stop. A second one kills it.
	context.AfterFunc(ctx, stop)

	finished := make(chan struct{})
	defer close(finished)
	go limitStop(ctx, finished, exitLate)

	if err := app.Run(ctx, args); err != nil {
		fmt.Fprintln(app.ErrWriter, err)
		return 1
	}
	return 0
}
