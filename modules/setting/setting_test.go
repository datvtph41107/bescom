package setting

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

func TestLoadErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := Load(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file: %v", err)
	}
	if err := os.Mkdir("conf", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configFile, []byte("[database]\nprivate-password\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Load(); err == nil || strings.Contains(err.Error(), "private") {
		t.Fatalf("malformed file: %v", err)
	}
}

func TestLoadUsesOnlyTheFile(t *testing.T) {
	oldAddr, oldPort := HTTPAddr, HTTPPort
	t.Cleanup(func() {
		_ = log.GetManager().Close()
		HTTPAddr, HTTPPort = oldAddr, oldPort
	})
	t.Setenv("HTTP_PORT", "9091")
	t.Chdir(t.TempDir())
	if err := os.Mkdir("conf", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configFile, []byte("[server]\nHTTP_PORT = 9090\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	if HTTPPort != "9090" {
		t.Fatalf("HTTPPort = %q", HTTPPort)
	}
}

func TestServerDefaults(t *testing.T) {
	oldAddr, oldPort := HTTPAddr, HTTPPort
	t.Cleanup(func() { HTTPAddr, HTTPPort = oldAddr, oldPort })
	for _, tc := range []struct{ raw, addr, port string }{
		{"", "0.0.0.0", "3000"},
		{"[server]\nHTTP_ADDR =\nHTTP_PORT =", "0.0.0.0", "3000"},
		{"[server]\nHTTP_ADDR = 127.0.0.1\nHTTP_PORT = 0", "127.0.0.1", "0"},
	} {
		cfg, err := ini.Load([]byte(tc.raw))
		if err != nil {
			t.Fatal(err)
		}
		loadServerFrom(cfg)
		if HTTPAddr != tc.addr || HTTPPort != tc.port {
			t.Errorf("%q: %s:%s", tc.raw, HTTPAddr, HTTPPort)
		}
	}
}
