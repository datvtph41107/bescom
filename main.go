package main

import (
	"os"

	"github.com/datvtph41107/bescom/cmd"
)

var Version = "development"

func main() {
	app := cmd.NewMainApp(Version)
	os.Exit(cmd.RunMainApp(app, os.Args...))
}
