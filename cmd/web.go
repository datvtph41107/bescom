package cmd

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/datvtph41107/bescom/api"
	database "github.com/datvtph41107/bescom/db"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/urfave/cli/v3"
)

func newWebCommand() *cli.Command {
	return &cli.Command{
		Name:         "web",
		OnUsageError: usageError,
		Action:       runWeb,
	}
}

var ErrLogDrainTimeout = errors.New("logger drain timed out")

func runWeb(parent context.Context, c *cli.Command) (runErr error) {
	if c.Args().Present() {
		return errors.New("expected bescom or bescom web without arguments")
	}

	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := setting.InitWebSettings()
	if err != nil {
		return err
	}
	if cfg.Environment == "production" {
		return errors.New("canonical development schema is not approved for production; restore production integrity requirements first")
	}
	// Stop logging last, after all producers have stopped.
	stopLogging := log.StartConsole(setting.Log.Level)
	defer func() {
		if !stopLogging() && runErr != nil {
			runErr = errors.Join(runErr, ErrLogDrainTimeout)
		}
	}()

	writers := setting.Log.NewWriters()
	logs := api.StartHTTPLoggers(writers)
	tracer := database.StartLogger(writers.Database)
	showWebStartupMessage("Prepare to run web server")
	return serveAPI(ctx, cfg, logs, tracer)
}

func showWebStartupMessage(msg string) {
	log.Info("BESCOM version: %s%s", setting.AppVer, setting.AppBuiltWith)
	log.Info("* RunMode: %s", setting.RunMode)
	log.Info("* AppPath: %s", setting.AppPath)
	log.Info("* WorkPath: %s", setting.AppWorkPath)
	log.Info("* ConfigFile: %s", setting.CustomConf)
	log.Info("* HTTP bind address (configured): %s", setting.Server.ListenAddr())
	log.Info("%s", msg)
}
