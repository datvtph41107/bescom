package cmd

import (
	"context"

	"github.com/urfave/cli/v3"
)

type AppVersion struct {
	Version string
	Extra   string
}

func NewMainApp(v AppVersion) *cli.Command {
	web := newWebCommand()
	app := &cli.Command{
		Name:            "bescom",
		Version:         v.Version + v.Extra,
		HideHelp:        true,
		HideHelpCommand: true,
		DefaultCommand:  web.Name,
		Commands:        []*cli.Command{web},
		OnUsageError:    usageError,
		// main owns logging and the final exit code.
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
	}
	app.Flags = []cli.Flag{
		&cli.StringFlag{
			Name: "config", Aliases: []string{"c"}, TakesFile: true,
			Usage: "Path to app.ini (default: conf/app.ini)",
		},
	}
	return app
}

func RunMainApp(app *cli.Command, args ...string) error {
	return app.Run(context.Background(), args)
}

func usageError(_ context.Context, _ *cli.Command, err error, _ bool) error { return err }
