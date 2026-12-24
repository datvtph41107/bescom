package setting

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
)

func fixture(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	t.Chdir(root)
	oldApp, oldWork, oldConf, oldMode, oldLog := AppPath, AppWorkPath, CustomConf, RunMode, Log
	t.Cleanup(func() { AppPath, AppWorkPath, CustomConf, RunMode, Log = oldApp, oldWork, oldConf, oldMode, oldLog })
	for _, k := range []string{"APP_ENV", "LOG_LEVEL"} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}
}
func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestStartupPaths(t *testing.T) {
	fixture(t)
	write(t, "conf/app.ini", "[log]\n")
	write(t, "conf/app.dev.ini", "[log]\nLEVEL=debug\n")
	for _, tc := range []struct {
		mode, file string
		level      log.Level
	}{{"local", "app.ini", log.INFO}, {"dev", "app.dev.ini", log.DEBUG}, {"production", "app.production.ini", log.WARN}} {
		if tc.mode == "dev" {
			write(t, ".env", "APP_ENV=dev\n")
		}
		if tc.mode == "production" {
			t.Setenv("APP_ENV", "production")
			if err := InitWorkPathAndCommonConfig(); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("missing production config: %v", err)
			}
			if RunMode != "dev" || Log.Level != log.DEBUG {
				t.Fatal("partial settings published")
			}
			write(t, "conf/app.production.ini", "[log]\nLEVEL=warn\n")
		}
		if err := InitWorkPathAndCommonConfig(); err != nil {
			t.Fatal(err)
		}
		work, _ := os.Getwd()
		if RunMode != tc.mode || Log.Level != tc.level || AppWorkPath != work || !filepath.IsAbs(AppPath) || CustomConf != filepath.Join(work, "conf", tc.file) {
			t.Fatalf("%s %s %s", RunMode, CustomConf, Log.Level)
		}
	}
}
func TestLogLevelPriority(t *testing.T) {
	fixture(t)
	write(t, "conf/app.ini", "[log]\nLEVEL=warning\nlogger.db.MODE=invalid\n[server]\nHTTP_PORT=invalid\n")
	for i, want := range []log.Level{log.WARN, log.DEBUG, log.ERROR} {
		if i == 1 {
			write(t, ".env", "LOG_LEVEL=debug\nLOG_LEVEL=info\n")
		}
		if i == 2 {
			t.Setenv("LOG_LEVEL", "error")
		}
		if err := InitWorkPathAndCommonConfig(); err != nil || Log.Level != want {
			t.Fatalf("want %v, got %v, err %v", want, Log.Level, err)
		}
	}
	write(t, "conf/app.ini", "[log]\nLEVEL=invalid\n")
	if err := InitWorkPathAndCommonConfig(); err == nil || Log.Level != log.ERROR {
		t.Fatal("invalid INI under override")
	}
}

func TestInvalidSources(t *testing.T) {
	for _, tc := range []struct{ name, dot, ini string }{
		{"empty mode", "APP_ENV=", "[log]"}, {"invalid mode", "APP_ENV=../x", "[log]"}, {"bad dotenv", "badSecret", "[log]"}, {"bad ini", "", "[badSecret"}, {"missing log", "", "[dummy]"}, {"empty level", "LOG_LEVEL=", "[log]"}, {"bad level", "LOG_LEVEL=badSecret", "[log]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture(t)
			write(t, ".env", tc.dot)
			write(t, "conf/app.ini", tc.ini)
			if err := InitWorkPathAndCommonConfig(); err == nil || strings.Contains(err.Error(), "badSecret") {
				t.Fatalf("unexpected error %v", err)
			}
		})
	}
}

func TestLogLevelSnapshot(t *testing.T) {
	fixture(t)
	const path = "conf/app.ini"
	write(t, path, "[log]\n")
	cfg, err := loadINI(path)
	if err != nil {
		t.Fatal(err)
	}
	sec, err := cfg.GetSection("log")
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, "[log]\nLEVEL=trace\n")
	for _, env := range []envValues{nil, {"LOG_LEVEL": "debug"}} {
		want := log.INFO
		if env != nil {
			want = log.DEBUG
		}
		got, err := loadLogFrom(cfg, env)
		if err != nil || got.Level != want || sec.HasKey("LEVEL") {
			t.Fatalf("want %v without inserting LEVEL, got %v, err %v", want, got.Level, err)
		}
	}
	fresh, err := loadINI(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := loadLogFrom(fresh, nil)
	if err != nil || got.Level != log.TRACE {
		t.Fatalf("fresh snapshot: %v, err %v", got.Level, err)
	}
}

func TestInvalidINILevelWithOverride(t *testing.T) {
	fixture(t)
	t.Setenv("LOG_LEVEL", "info")
	for _, value := range []string{"", "bogus", "fatal"} {
		write(t, "conf/app.ini", "[log]\nLEVEL="+value+"\n")
		if err := InitWorkPathAndCommonConfig(); err == nil || !strings.Contains(err.Error(), "invalid LEVEL in [log]") {
			t.Fatalf("LEVEL=%q: %v", value, err)
		}
	}
}
