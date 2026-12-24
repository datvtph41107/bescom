package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/urfave/cli/v3"
)

// Keep the existing CLI entry point. This checkpoint ends after initialization.
func newWebCommand() *cli.Command {
	return &cli.Command{
		Name:         "web",
		ArgValidator: validateWebArguments,
		Before:       prepareWeb,
		Action:       runWeb,
	}
}

func validateWebArguments(_ context.Context, c *cli.Command) error {
	if c.Args().Present() {
		return fmt.Errorf("%w: unexpected argument %q (expected bescom or bescom web)", ErrUsage, c.Args().First())
	}
	return nil
}

func prepareWeb(ctx context.Context, _ *cli.Command) (context.Context, error) {
	if err := ctx.Err(); err != nil {
		return ctx, err
	}
	return ctx, setting.InitWorkPathAndCommonConfig()
}

func runWeb(ctx context.Context, _ *cli.Command) (runErr error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	stopLogging := log.StartConsole(setting.Log.Level)
	defer func() {
		if !stopLogging() {
			runErr = errors.Join(runErr, ErrLogDrainTimeout)
		}
	}()

	showWebStartupMessage()
	return ctx.Err()
}

func showWebStartupMessage() {
	log.Info("Starting BESCOM on PID: %d", os.Getpid())
	log.Info("BESCOM version: %s%s", setting.AppVer, setting.AppBuiltWith)
	log.Info("* RunMode: %s", setting.RunMode)
	log.Info("* AppPath: %s", setting.AppPath)
	log.Info("* WorkPath: %s", setting.AppWorkPath)
	log.Info("* ConfigFile: %s", setting.CustomConf)
	log.Info("* LogLevel: %s", setting.Log.Level)
	log.Info("Application initialization completed")
}
