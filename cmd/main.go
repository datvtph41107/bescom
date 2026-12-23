package cmd

import (
	"context"
	"errors"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/urfave/cli/v3"
)

type AppVersion struct {
	Version string
	Extra   string
}

func NewMainApp(v AppVersion) *cli.Command {
	app := &cli.Command{}
	app.Name = "bescom"
	app.Version = v.Version + v.Extra
	app.HideHelp = true
	app.HideHelpCommand = true
	app.OnUsageError = usageError
	// RunMainApp reports errors and decides the exit status.
	app.ExitErrHandler = func(context.Context, *cli.Command, error) {}

	web := newWebCommand()
	app.Commands = []*cli.Command{web}
	app.DefaultCommand = web.Name
	return app
}

func usageError(_ context.Context, _ *cli.Command, err error, _ bool) error {
	return err
}

func RunMainApp(app *cli.Command, args ...string) int {
	if err := app.Run(context.Background(), args); err != nil {
		// A drain timeout can mean stderr itself is blocked.
		if !errors.Is(err, ErrLogDrainTimeout) {
			// Bound the final synchronous diagnostic if stderr is full.
			done := make(chan struct{})
			go func() { defer close(done); log.Error("application failed: %v", err) }()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
			}
		}
		return 1
	}
	return 0
}
