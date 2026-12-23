package cmd

import (
	"os"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/api"
	database "github.com/datvtph41107/bescom/db"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
)

const webLogINI = `[log]
LEVEL = info
logger.router.MODE = router
logger.access.MODE = console
logger.db.MODE = console
[log.router]
MODE = console
LEVEL = debug
[log.db]
LEVEL = warn
`

func setupWebLogging(t *testing.T) {
	t.Helper()
	oldLog, mode, app, work, conf := setting.Log, setting.RunMode, setting.AppPath, setting.AppWorkPath, setting.CustomConf
	t.Cleanup(func() {
		setting.Log, setting.RunMode, setting.AppPath, setting.AppWorkPath, setting.CustomConf = oldLog, mode, app, work, conf
	})
	oldServer := setting.Server
	t.Cleanup(func() { setting.Server = oldServer })
	t.Setenv("HTTP_ADDR", "")
	if err := os.Unsetenv("HTTP_ADDR"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "local")
	t.Setenv("LOG_LEVEL", "error")
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("conf/app.ini", []byte(webLogINI), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestWebLogLifecycle(t *testing.T) {
	setupWebLogging(t)
	bootstrap := log.GetLogger(log.DEFAULT)
	if err := setting.InitWorkPathAndCommonConfig(); err != nil {
		t.Fatal(err)
	}
	if log.GetLogger(log.DEFAULT) != bootstrap {
		t.Fatal("settings started a logger")
	}
	stop := log.StartConsole(setting.Log.Level)
	defer stop()
	writers := setting.Log.NewWriters()
	api.StartHTTPLoggers(writers)
	if database.StartLogger(writers.Database) == nil {
		t.Fatal("missing tracer")
	}
	for _, tc := range []struct {
		name  string
		level log.Level
	}{
		{log.DEFAULT, log.ERROR}, {"router", log.DEBUG}, {"access", log.INFO}, {"db", log.WARN}, {"security", log.WARN},
	} {
		l := log.GetLogger(tc.name)
		t.Logf("%s=%s", tc.name, l.GetLevel())
		if l == bootstrap || l.GetLevel() != tc.level {
			t.Fatal(tc.name)
		}
	}
	if !stop() || log.GetLogger(log.DEFAULT) != bootstrap {
		t.Fatal("cleanup failed")
	}
	again := setting.Log.NewWriters()
	if again.Router.Writer == writers.Router.Writer || again.Database.Writer == writers.Database.Writer || again.Access == writers.Access {
		t.Fatal("retired writer reused")
	}
}

func TestWebStartupFilter(t *testing.T) {
	setupWebLogging(t)
	// Stop before any DB or network I/O, after the startup message.
	t.Setenv("DATABASE_URL", "postgres://%zz")
	t.Setenv("SMTP_HOST", "127.0.0.1")
	t.Setenv("SMTP_PORT", "2525")
	t.Setenv("SMTP_FROM", "test@example.invalid")
	t.Setenv("SMTP_TLS_MODE", "none")
	t.Setenv("AUTH_OTP_KEY", strings.Repeat("ab", 32))
	for _, k := range []string{"SMTP_USERNAME", "SMTP_PASSWORD", "GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GOOGLE_REDIRECT_URI"} {
		t.Setenv(k, "")
	}
	bootstrap := log.GetLogger(log.DEFAULT)
	for _, level := range []string{"info", "error", "info"} {
		t.Setenv("LOG_LEVEL", level)
		f, err := os.CreateTemp(t.TempDir(), "stderr")
		if err != nil {
			t.Fatal(err)
		}
		original := os.Stderr
		func() {
			os.Stderr = f
			defer func() { os.Stderr = original; f.Close() }()
			if code := RunMainApp(NewMainApp(AppVersion{}), "bescom", "web"); code != 1 {
				t.Fatal(code)
			}
		}()
		if log.GetLogger(log.DEFAULT) != bootstrap {
			t.Fatal("manager still running")
		}
		b, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		visible := strings.Contains(string(b), "Prepare to run web server")
		t.Logf("level=%s startupVisible=%t", level, visible)
		if visible != (level == "info") {
			t.Fatalf("unexpected output %q", b)
		}
	}
}

func TestWebOptionalLoggersOff(t *testing.T) {
	setupWebLogging(t)
	if err := os.WriteFile("conf/app.ini", []byte("[log]\nlogger.router.MODE=\nlogger.access.MODE=\nlogger.db.MODE=\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := setting.InitWorkPathAndCommonConfig(); err != nil {
		t.Fatal(err)
	}
	stop := log.StartConsole(setting.Log.Level)
	defer stop()
	writers := setting.Log.NewWriters()
	if writers.Access != nil || writers.Router.Writer != nil || writers.Database.Writer != nil {
		t.Fatal("unexpected writer")
	}
	api.StartHTTPLoggers(writers)
	if database.StartLogger(writers.Database) != nil {
		t.Fatal("unexpected tracer")
	}
	if log.GetLogger("security").GetLevel() != log.WARN {
		t.Fatal("security logging disabled")
	}
}
