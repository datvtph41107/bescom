package setting

import (
	"errors"
	"os"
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
		{"first port", "[server]\nHTTP_PORT = 1\n", 1},
		{"last port", "[server]\nHTTP_PORT = 65535\n", 65535},
		{"missing section", "[other]\nHTTP_PORT = 8080\n", 0},
		{"missing key", "[server]\n", 0},
		{"invalid port", "[server]\nHTTP_PORT = abc\n", 0},
		{"zero port", "[server]\nHTTP_PORT = 0\n", 0},
		{"out of range", "[server]\nHTTP_PORT = 65536\n", 0},
		{"invalid INI", "[server\nHTTP_PORT = 8080\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.Mkdir("conf", 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile("conf/app.ini", []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load()
			if tc.port == 0 {
				if err == nil {
					t.Fatal("expected configuration error")
				}
				return
			}
			if err != nil || cfg.Server.HTTPPort != tc.port {
				t.Fatalf("Load = %+v, %v; want port %d", cfg, err, tc.port)
			}
		})
	}
}

func TestMissingFile(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := Load(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load error = %v, want missing file", err)
	}
}

func TestServerListenAddr(t *testing.T) {
	server := Server{HTTPPort: 9090}
	if addr := server.ListenAddr(); addr != "127.0.0.1:9090" {
		t.Fatalf("unexpected listen address %q", addr)
	}
}
