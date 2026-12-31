package main

import (
	"fmt"
	"os"

	"github.com/datvtph41107/bescom/cmd"
	"github.com/datvtph41107/bescom/modules/log"
)

var Version = "development"

func main() {
	app := cmd.NewMainApp(Version)
	code := cmd.RunMainApp(app, os.Args...)
	if err := log.GetManager().Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if code != 0 {
		os.Exit(code)
	}
}
