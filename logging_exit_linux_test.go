package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A live reader keeps the pipe open but does not consume anything. Debug
// blocks the worker. Info blocks only the final bootstrap diagnostic.
func TestFullStderrExit(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, level := range []string{"debug", "info"} {
		t.Run(level, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			defer w.Close()
			size, _, errno := syscall.Syscall(syscall.SYS_FCNTL, w.Fd(), syscall.F_GETPIPE_SZ, 0)
			if errno != 0 {
				t.Fatal(errno)
			}
			if _, err := w.Write(make([]byte, size)); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, "-test.run=^TestStartupLogLevel$")
			cmd.Dir = t.TempDir()
			cmd.Env = []string{
				"BESCOM_LOG_TEST_CHILD=1", "APP_ENV=local", "DATABASE_URL=postgres://%zz",
				"SMTP_HOST=127.0.0.1", "SMTP_PORT=2525", "SMTP_TLS_MODE=none", "SMTP_FROM=check@example.invalid",
				"AUTH_OTP_KEY=" + strings.Repeat("00", 32), "LOG_LEVEL=" + level,
			}
			cmd.Stderr = w
			start := time.Now()
			err = cmd.Run()
			elapsed := time.Since(start)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || elapsed < 1900*time.Millisecond || ctx.Err() != nil {
				t.Fatalf("elapsed=%v exit=%v", elapsed, err)
			}
			t.Logf("elapsed=%v status=%d", elapsed, exit.ExitCode())
		})
	}
}
