package main

import (
	"os"

	"github.com/datvtph41107/bescom/cmd"
)

var Version = "development"

func main() {
	app := cmd.NewMainApp(Version)
	if code := cmd.RunMainApp(app, os.Args...); code != 0 {
		os.Exit(code)
	}
}
