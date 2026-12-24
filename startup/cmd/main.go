package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/urfave/cli/v3"
)

type AppVersion struct {
	Version string
	Extra   string
}

var (
	ErrUsage           = errors.New("incorrect usage")
	ErrLogDrainTimeout = errors.New("logger drain timed out")
)

func NewMainApp(appVer AppVersion) *cli.Command {
	app := &cli.Command{}
	app.Name = "bescom"
	app.Version = appVer.Version + appVer.Extra
	app.HideHelp = true

	webCmd := newWebCommand()
	app.DefaultCommand = webCmd.Name
	app.Commands = []*cli.Command{webCmd}
	return app
}

// v3.14.0 does not inherit the root parser hook on subcommands.
func setCLIOnUsageError(app *cli.Command) {
	_ = app.Walk(func(c *cli.Command) error {
		c.OnUsageError = onUsageError
		return nil
	})
}

func onUsageError(_ context.Context, c *cli.Command, err error, _ bool) error {
	return fmt.Errorf("%w: %s: %w", ErrUsage, c.FullName(), err)
}

// RunMainApp owns signal registration and the final diagnostic.
// Commands must return ordinary Go errors: cli.Exit can bypass this function's defers.
func RunMainApp(app *cli.Command, args ...string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	setCLIOnUsageError(app)
	err := app.Run(ctx, args)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, ErrLogDrainTimeout):
		// A timed-out writer may still be blocked on stderr.
		return 1
	case errors.Is(err, ErrUsage):
		fmt.Fprintln(app.ErrWriter, err)
		return 2
	default:
		reportFailure(err)
		return 1
	}
}

// After logger shutdown the bootstrap writer is synchronous. Bound the wait
// so a blocked stderr cannot prevent the process from exiting on failure.
func reportFailure(err error) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		log.Error("application failed: %v", err)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
}
