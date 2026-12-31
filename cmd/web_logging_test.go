package cmd

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
)

func TestWebLoggingLifecycle(t *testing.T) {
	oldAddr, oldPort := setting.HTTPAddr, setting.HTTPPort
	t.Cleanup(func() {
		setting.HTTPAddr, setting.HTTPPort = oldAddr, oldPort
	})
	bootstrap := log.GetManager()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	reserved := listener.Addr().(*net.TCPAddr).Port
	for _, tc := range []struct {
		name, config string
		port         int
	}{
		{"file", "[log]\nMODE=file", 0},
		{"partial", "[log]\nMODE=file,broken\n[log.broken]\nTYPE=file\nFILE_NAME=missing/debug.log", 0},
		{"bind failure", "[log]\nMODE=file", reserved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.Mkdir("conf", 0o700); err != nil {
				t.Fatal(err)
			}
			config := fmt.Sprintf("[server]\nHTTP_ADDR=127.0.0.1\nHTTP_PORT=%d\n%s\n", tc.port, tc.config)
			if err := os.WriteFile("conf/app.ini", []byte(config), 0o600); err != nil {
				t.Fatal(err)
			}
			app := NewMainApp("test")
			t.Cleanup(func() { _ = log.GetManager().Close() })
			// A cancelled context requests shutdown as soon as the listener starts.
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			err := app.Run(ctx, []string{"bescom", "web"})
			if tc.port == 0 && err != nil {
				t.Fatal(err)
			}
			if tc.port != 0 && (err == nil || !strings.Contains(err.Error(), "listen HTTP")) {
				t.Fatalf("bind error: %v", err)
			}
			if log.GetManager() != bootstrap || log.GetLevel() != log.INFO {
				t.Fatal("unexpected logger after shutdown")
			}
			// app.Run returns before the process owner closes the manager.
			if err := log.GetManager().Close(); err != nil {
				t.Fatal(err)
			}
			if log.GetLevel() != log.NONE {
				t.Fatal("default writer still attached")
			}
			data, err := os.ReadFile("bescom.log")
			if err != nil {
				t.Fatal(err)
			}
			if tc.port == 0 && bytes.Count(data, []byte("Listening on")) != 1 {
				t.Fatalf("startup log: %s", data)
			}
			if tc.port == 0 && bytes.Count(data, []byte("HTTP server stopped")) != 1 {
				t.Fatalf("shutdown log: %s", data)
			}
			if tc.port != 0 && bytes.Contains(data, []byte("Listening on")) {
				t.Fatalf("announced an address before binding it: %s", data)
			}
			// The startup message must also help when a later step fails.
			for _, want := range []string{"BESCOM version: test built with go", "* ConfigFile: " + setting.ConfigFile, "* Database: not configured"} {
				if bytes.Count(data, []byte(want)) != 1 {
					t.Fatalf("missing %q: %s", want, data)
				}
			}
		})
	}
}
