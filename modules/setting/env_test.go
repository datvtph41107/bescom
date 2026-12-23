package setting

import (
	"github.com/datvtph41107/bescom/modules/log"
	"os"
	"testing"
)

func TestEnvironmentPriority(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "dev")
	t.Setenv("LOG_LEVEL", "warn")
	if err := os.WriteFile(".env", []byte("APP_ENV=local\nLOG_LEVEL=debug\n"), 0600); err != nil {
		t.Fatal(err)
	}
	e, _, err := readDotEnv()
	if err != nil || e.get("APP_ENV") != "dev" || e.get("LOG_LEVEL") != "warn" {
		t.Fatalf("process precedence: %v", err)
	}
	if err := os.Unsetenv("LOG_LEVEL"); err != nil {
		t.Fatal(err)
	}
	if e.get("LOG_LEVEL") != "debug" {
		t.Fatal("expected .env fallback")
	}
}

func TestLogINISelection(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg, err := ResolveLogConfig("", log.INFO)
	if err != nil || cfg.Path != "" {
		t.Fatalf("optional default: %v", err)
	}
	if _, err = ResolveLogConfig("conf/app.ini", log.INFO); err == nil {
		t.Fatal("explicit path must exist")
	}
}
