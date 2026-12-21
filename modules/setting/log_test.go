package setting

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
)

func TestRouterWriter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.ini")
	routerCfg, err := LoadLogConfig(path, log.INFO)
	w := routerCfg.Router.Writer
	if w != nil || err != nil {
		t.Fatal("missing file")
	}
	for _, tc := range []struct {
		cfg   string
		level log.Level
		fail  bool
	}{
		{"", log.INFO, false},
		{"MODE=console\nlogger.router.MODE=,\nLEVEL=warn", log.WARN, false},
		{"logger.router.MODE=", log.NONE, false},
		{"logger.router.MODE=router\n[log.router]\nMODE=console\nLEVEL=debug", log.DEBUG, false},
		{"logger.router.MODE=console,file", 0, true},
		{"logger.router.MODE=file", 0, true},
		{"LEVEL=bad", 0, true},
	} {
		if err := os.WriteFile(path, []byte("[log]\n"+tc.cfg+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		routerCfg, err := LoadLogConfig(path, log.INFO)
		w := routerCfg.Router.Writer
		if (err != nil) != tc.fail {
			t.Fatalf("%q: %v", tc.cfg, err)
		}
		if tc.fail {
			continue
		}
		if tc.level == log.NONE {
			if w != nil {
				t.Fatal("expected disabled")
			}
			continue
		}
		if w == nil || w.GetLevel() != tc.level {
			t.Fatalf("%q: wrong level", tc.cfg)
		}
	}
}

func TestRouterFromINI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.ini")
	const config = `[log]
MODE = console
LEVEL = info
logger.router.MODE = router

[log.router]
MODE = console
LEVEL = debug
COLORIZE = false
PREFIX = "[router] "
`
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	routerCfg, err := LoadLogConfig(path, log.INFO)
	w := routerCfg.Router.Writer
	if err != nil || w == nil {
		t.Fatalf("load: %v", err)
	}
	var routes, app bytes.Buffer
	w.Base().OutputWriteCloser = util.NopCloser{Writer: &routes}
	d := log.NewEventWriterConsole("console-stderr", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
	d.Base().OutputWriteCloser = util.NopCloser{Writer: &app}
	stop := log.StartDefault(d)
	defer stop()
	router := log.GetLogger("router")
	router.ReplaceAllWriters(w)
	log.Debug("default filtered")
	log.Info("ready")
	router.Log(0, &log.Event{Level: log.DEBUG}, "GET /settings 200")
	if !stop() {
		t.Fatal("timeout")
	}
	t.Logf("default=%q router=%q", app.String(), routes.String())
	if !strings.Contains(app.String(), "[I] ready") || strings.Contains(app.String(), "filtered") || strings.Contains(app.String(), "GET /settings") || !strings.HasPrefix(routes.String(), "[router] ") || !strings.Contains(routes.String(), "[D] GET /settings 200") || strings.Contains(routes.String(), "ready") {
		t.Fatal("routing")
	}
}

func TestRouterThresholdConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.ini")
	for _, tc := range []struct {
		line    string
		want    time.Duration
		invalid bool
	}{
		{"", 0, false}, {"SLOW_THRESHOLD=0", 0, false}, {"SLOW_THRESHOLD=3s", 3 * time.Second, false},
		{"SLOW_THRESHOLD=1.5s", 1500 * time.Millisecond, false}, {"SLOW_THRESHOLD=-1s", 0, true},
		{"SLOW_THRESHOLD=300", 0, true}, {"SLOW_THRESHOLD=", 0, true}, {"SLOW_THRESHOLD=bad", 0, true},
	} {
		data := "[log]\nlogger.router.MODE=console\n[log.router]\n" + tc.line + "\n"
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := LoadLogConfig(path, log.INFO)
		if (err != nil) != tc.invalid || cfg.Router.SlowThreshold != tc.want {
			t.Errorf("%s: %v %v", tc.line, cfg.Router.SlowThreshold, err)
		}
	}
}

func TestAccessMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.ini")
	for _, mode := range []string{"", "logger.access.MODE=", "logger.access.MODE=file", "logger.access.MODE=console,file"} {
		if err := os.WriteFile(path, []byte("[log]\n"+mode+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := LoadLogConfig(path, log.INFO)
		if (err != nil) != strings.Contains(mode, "file") || cfg.Access != nil {
			t.Errorf("%q: %v", mode, err)
		}
	}
}

func TestRouterConsoleColor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.ini")
	for _, tc := range []struct {
		global, local string
		want          bool
	}{
		{"", "", log.CanColorStderr},
		{"COLORIZE=true", "", true},
		{"COLORIZE=true", "COLORIZE=false", false},
		{"COLORIZE=false", "COLORIZE=true", true},
	} {
		ini := "[log]\nlogger.router.MODE=router\n" + tc.global + "\n[log.router]\nMODE=console\n" + tc.local + "\n"
		if err := os.WriteFile(path, []byte(ini), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := LoadLogConfig(path, log.INFO)
		if err != nil || cfg.Router.Writer == nil {
			t.Fatal(err)
		}
		if got := cfg.Router.Writer.Base().Mode.Colorize; got != tc.want {
			t.Errorf("%q colorize=%t, want %t", ini, got, tc.want)
		}
	}
}
