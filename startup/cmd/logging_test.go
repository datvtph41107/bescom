package cmd

import (
	"context"
	"os"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/urfave/cli/v3"
)

func TestBootstrapLifecycle(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "local")
	t.Setenv("LOG_LEVEL", "info")
	bootstrap := log.GetLogger(log.DEFAULT)
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("conf/app.ini", []byte("[log]\nLEVEL=info\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"bescom"}, {"bescom", "web"}} {
		if code := RunMainApp(NewMainApp(AppVersion{}), args...); code != 0 {
			t.Fatal(code)
		}
		if log.GetLogger(log.DEFAULT) != bootstrap {
			t.Fatal("bootstrap logger not restored")
		}
	}
	if err := os.Remove("conf/app.ini"); err != nil {
		t.Fatal(err)
	}
	app := NewMainApp(AppVersion{})
	app.Commands[0].Action = func(context.Context, *cli.Command) error { t.Fatal("action ran after failed Before"); return nil }
	if code := RunMainApp(app, "bescom"); code != 1 {
		t.Fatal(code)
	}
	if log.GetLogger(log.DEFAULT) != bootstrap {
		t.Fatal("logger started for invalid config")
	}
}
