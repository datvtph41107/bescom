package main

import (
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/datvtph41107/bescom/cmd"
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
	app := cmd.NewMainApp(cmd.AppVersion{
		Version: setting.AppVer,
		Extra:   setting.AppBuiltWith,
	})
	// RunMainApp returns only after command cleanup has run.
	os.Exit(cmd.RunMainApp(app, os.Args...))
}

func formatBuiltWith() string {
	builtWith := " built with " + runtime.Version()
	if Tags == "" {
		return builtWith
	}
	return builtWith + " : " + strings.ReplaceAll(Tags, " ", ", ")
}
