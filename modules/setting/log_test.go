package setting

import (
	"os"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

func parseLog(t *testing.T, raw string) *ini.File {
	t.Helper()
	cfg, err := ini.Load([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func configuredManager(t *testing.T, raw string) *log.LoggerManager {
	t.Helper()
	m := log.NewManager()
	t.Cleanup(func() {
		if err := m.Close(); err != nil {
			t.Error(err)
		}
	})
	m.GetLogger(log.DEFAULT).ReplaceAllWriters(log.NewEventWriterConsole("console", log.WriterMode{Level: log.INFO}))
	if err := initManagedLoggers(m, parseLog(t, raw)); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLogDefaults(t *testing.T) {
	off := configuredManager(t, "[log.file]\nFILE_NAME = unused.log")
	on := configuredManager(t, "[log]")
	for _, name := range []string{log.DEFAULT, "router", "database", "access"} {
		if off.GetLogger(name).GetLevel() != log.NONE {
			t.Errorf("%s active without [log]", name)
		}
		want := log.INFO
		if name == "access" {
			want = log.NONE
		}
		if got := on.GetLogger(name).GetLevel(); got != want {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
}

func TestLogOverrides(t *testing.T) {
	t.Chdir(t.TempDir())
	m := configuredManager(t, `[log]
MODE = console, file
LEVEL = Warn
logger.router.MODE =
logger.database.MODE = diagnostic
[log.file]
LEVEL = Error
[log.diagnostic]
TYPE = file
FILE_NAME = diagnostic.log`)
	if m.GetLogger(log.DEFAULT).GetLevel() != log.WARN || m.GetLogger("router").GetLevel() != log.NONE ||
		m.GetLogger("database").GetLevel() != log.WARN {
		t.Fatal("incorrect inheritance or disabled route")
	}
	m.GetLogger(log.DEFAULT).Warn("console-only")
	m.GetLogger(log.DEFAULT).Error("file-error")
	m.GetLogger("database").Warn("database-warning")
	assertEvents(t, "bescom.log", "file-error")
	assertEvents(t, "diagnostic.log", "database-warning")
}

func assertEvents(t *testing.T, file string, want ...string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != len(want) {
		t.Fatalf("%s: %q, want %v", file, data, want)
	}
	for i, msg := range want {
		if !strings.HasSuffix(lines[i], msg) {
			t.Errorf("%s: %q, want %q", file, lines[i], msg)
		}
	}
}

func TestLogExample(t *testing.T) {
	raw, err := os.ReadFile("../../conf/app.example.ini")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	lines := strings.Split(string(raw), "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "; logger.") || strings.HasPrefix(line, "; [log.") || strings.HasPrefix(line, "; TYPE =") || strings.HasPrefix(line, "; FILE_NAME =") || strings.HasPrefix(line, "; LEVEL =") {
			lines[i] = strings.TrimPrefix(line, "; ")
		}
	}
	m := configuredManager(t, strings.Join(lines, "\n"))
	m.GetLogger(log.DEFAULT).Info("app")
	m.GetLogger("router").Debug("router")
	m.GetLogger("database").Debug("database")
	m.GetLogger("access").Info("access")
	assertEvents(t, "bescom.log", "app")
	assertEvents(t, "debug.log", "router", "database")
	assertEvents(t, "database.log", "database")
	assertEvents(t, "access.log", "access")
}

func TestLogInvalidWriters(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, spec := range []string{"TYPE = file", "TYPE = file\nLEVEL = Debgu\nFILE_NAME = test.log", "TYPE = console,file\nFILE_NAME = test.log", "MODE = file\nFILE_NAME = test.log"} {
		m := configuredManager(t, "[log]\nMODE = console,bad\nlogger.database.MODE=bad\n[log.bad]\n"+spec)
		if m.GetLogger(log.DEFAULT).GetLevel() != log.INFO || m.GetLogger("database").GetLevel() != log.NONE {
			t.Fatalf("invalid spec: %s", spec)
		}
	}
}

func TestColorizeAppliesToConsole(t *testing.T) {
	old := log.CanColorStderr
	defer func() { log.CanColorStderr = old }()
	for _, tc := range []struct {
		terminal bool
		keys     string
		want     bool
	}{
		{true, "", true},
		{false, "", false},
		{true, "COLORIZE = false", false},
		{false, "COLORIZE = true", true},
	} {
		log.CanColorStderr = tc.terminal
		cfg, err := ini.Load([]byte("[log.console]\n" + tc.keys))
		if err != nil {
			t.Fatal(err)
		}
		if mode, _ := loadLogModeByName(cfg, "console", log.INFO); mode.Colorize != tc.want {
			t.Errorf("terminal=%v %q: Colorize=%v", tc.terminal, tc.keys, mode.Colorize)
		}
		if mode, _ := loadLogModeByName(cfg, "file", log.INFO); mode.Colorize {
			t.Error("file writer has colors")
		}
	}
}
