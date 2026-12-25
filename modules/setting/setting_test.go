package setting

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("HTTP_PORT", "invalid-environment-value")
	for _, tc := range []struct {
		name string
		data string
		port int
	}{
		{"valid", "[server]\nHTTP_PORT = 9090\n", 9090},
		{"missing section", "[other]\nHTTP_PORT = 8080\n", 0},
		{"missing key", "[server]\n", 0},
		{"invalid port", "[server]\nHTTP_PORT = abc\n", 0},
		{"zero port", "[server]\nHTTP_PORT = 0\n", 0},
		{"out of range", "[server]\nHTTP_PORT = 65536\n", 0},
		{"invalid INI", "[server\nHTTP_PORT = 8080\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.ini")
			if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load(path)
			if tc.port == 0 {
				if err == nil {
					t.Fatal("expected configuration error")
				}
				return
			}
			if err != nil || cfg.HTTPPort != tc.port {
				t.Fatalf("Load = %+v, %v; want port %d", cfg, err, tc.port)
			}
		})
	}
}

func TestMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.ini")); err == nil {
		t.Fatal("expected missing file error")
	}
}
