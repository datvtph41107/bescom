package setting

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
)

func TestLogLevelPriority(t *testing.T) {
	for _, tc := range []struct {
		name, process, dot, base, router string
		app, route                       log.Level
	}{
		{"default", "-", "", "", "", log.INFO, log.INFO},
		{"ini", "-", "", "warn", "", log.WARN, log.WARN},
		{"dotenv", "-", "debug", "warn", "", log.DEBUG, log.DEBUG},
		{"process", "error", "debug", "warn", "", log.ERROR, log.ERROR},
		{"writer", "error", "debug", "info", "debug", log.ERROR, log.DEBUG},
		{"empty", "", "debug", "info", "", 0, 0},
		{"badINI", "error", "", "invalid", "", 0, 0},
		{"badProcess", "off", "debug", "info", "", 0, 0},
		{"badRouter", "warn", "", "info", "bad", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldApp, oldWork, oldConf, oldMode, oldLog := AppPath, AppWorkPath, CustomConf, RunMode, Log
			t.Cleanup(func() { AppPath, AppWorkPath, CustomConf, RunMode, Log = oldApp, oldWork, oldConf, oldMode, oldLog })
			oldServer := Server
			t.Cleanup(func() { Server = oldServer })
			t.Setenv("HTTP_ADDR", "")
			if err := os.Unsetenv("HTTP_ADDR"); err != nil {
				t.Fatal(err)
			}
			t.Chdir(t.TempDir())
			t.Setenv("APP_ENV", "local")
			t.Setenv("LOG_LEVEL", tc.process)
			if tc.process == "-" {
				if err := os.Unsetenv("LOG_LEVEL"); err != nil {
					t.Fatal(err)
				}
			}
			if tc.dot != "" {
				if err := os.WriteFile(".env", []byte("LOG_LEVEL="+tc.dot+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Mkdir("conf", 0700); err != nil {
				t.Fatal(err)
			}
			ini := "[log]\nlogger.router.MODE=router\n"
			if tc.base != "" {
				ini += "LEVEL=" + tc.base + "\n"
			}
			ini += "[log.router]\nMODE=console\n"
			if tc.router != "" {
				ini += "LEVEL=" + tc.router + "\n"
			}
			if err := os.WriteFile("conf/app.ini", []byte(ini), 0600); err != nil {
				t.Fatal(err)
			}
			err := InitWorkPathAndCommonConfig()
			if tc.app == log.UNDEFINED {
				if err == nil {
					t.Fatal("invalid configuration accepted")
				}
				t.Log(err)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if Log.Router.Console == nil {
				t.Fatal("no router writer")
			}
			actual := Log.Router.Console.Mode.Level
			t.Logf("application=%s router=%s", Log.Level, actual)
			if Log.Level != tc.app || actual != tc.route {
				t.Fatal("unexpected threshold")
			}
			if tc.name == "writer" {
				verifyLogOutput(t, Log.NewWriters())
			}
		})
	}
}

func verifyLogOutput(t *testing.T, cfg LogConfig) {
	t.Helper()
	var app, route bytes.Buffer
	writer := log.NewEventWriterConsole("app", log.WriterMode{Level: cfg.Level, WriterOption: log.WriterConsoleOption{Stderr: true}})
	writer.Base().OutputWriteCloser = util.NopCloser{Writer: &app}
	cfg.Router.Writer.Base().OutputWriteCloser = util.NopCloser{Writer: &route}
	stop := log.StartDefault(writer)
	defer stop()
	router := log.GetLogger("router")
	router.ReplaceAllWriters(cfg.Router.Writer)
	log.Info("app-info")
	log.Error("app-error")
	router.Log(0, &log.Event{Level: log.DEBUG}, "router-debug")
	if !stop() {
		t.Fatal("log drain timeout")
	}
	t.Logf("application=%q router=%q", app.String(), route.String())
	if strings.Contains(app.String(), "app-info") || !strings.Contains(app.String(), "app-error") || !strings.Contains(route.String(), "router-debug") {
		t.Fatal("unexpected output")
	}
}
