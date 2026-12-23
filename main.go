package main

import (
	"errors"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/datvtph41107/bescom/cmd"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
)

var (
	Version = "development"
	Tags    = ""
)

func init() {
	setting.AppVer = Version
	setting.AppBuiltWith = formatBuiltWith()
	setting.AppStartTime = time.Now().UTC()
}

func main() {
	app := cmd.NewMainApp(cmd.AppVersion{Version: setting.AppVer, Extra: setting.AppBuiltWith})
	if err := cmd.RunMainApp(app, os.Args...); err != nil {
		if !errors.Is(err, cmd.ErrLogDrainTimeout) {
			time.AfterFunc(2*time.Second, func() { os.Exit(1) })
			log.Error("application failed: %v", err)
		}
		os.Exit(1)
	}
}

func formatBuiltWith() string {
	version := runtime.Version()
	if len(Tags) == 0 {
		return " built with " + version
	}

	return " built with " + version + " : " + strings.ReplaceAll(Tags, " ", ", ")
}
