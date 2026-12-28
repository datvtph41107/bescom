package cmd

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Run the web action in a child process. If it ignores the config and
// starts serving on another address, the parent can still stop it.
func TestWebListener(t *testing.T) {
	if want := os.Getenv("BESCOM_TEST_LISTEN_ADDR"); want != "" {
		err := NewMainApp("test").Run(t.Context(), []string{"bescom", "web"})
		var op *net.OpError
		if !errors.As(err, &op) || op.Op != "listen" {
			t.Fatalf("expected listener error, got %v", err)
		}
		if want != "invalid" && (!errors.Is(err, syscall.EADDRINUSE) || op.Addr == nil || op.Addr.String() != want) {
			t.Fatalf("expected address in use at %s, got %v", want, err)
		}
		return
	}

	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	addr := occupied.Addr().String()
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ name, port, want string }{
		{"configured address", port, addr},
		{"invalid port", "65536", "invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "conf"), 0700); err != nil {
				t.Fatal(err)
			}
			data := []byte("[server]\nHTTP_PORT = " + tc.port + "\n")
			if err := os.WriteFile(filepath.Join(dir, "conf", "app.ini"), data, 0600); err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWebListener$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "BESCOM_TEST_LISTEN_ADDR="+tc.want)
			out, err := cmd.CombinedOutput()
			if ctx.Err() != nil {
				t.Fatalf("web did not return a listener error: %v\n%s", ctx.Err(), out)
			}
			if err != nil {
				t.Fatalf("web check: %v\n%s", err, out)
			}
		})
	}
}
