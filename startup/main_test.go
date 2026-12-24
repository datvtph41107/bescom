package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBinary(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "bescom.exe")
	build := exec.Command("go", "build", "-buildvcs=false", "-mod=vendor", "-ldflags", "-X main.Version=lab", "-o", exe, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	run := func(env string, code int, token string, args ...string) {
		t.Helper()
		c := exec.Command(exe, args...)
		c.Dir = root
		c.Env = []string{"APP_ENV=" + env, "NO_COLOR=1"}
		var stdout, stderr bytes.Buffer
		c.Stdout, c.Stderr = &stdout, &stderr
		err := c.Run()
		if c.ProcessState == nil || c.ProcessState.ExitCode() != code {
			t.Fatalf("args %v: %v %s", args, err, stderr.String())
		}
		out, diag := stdout.String(), stderr.String()
		if strings.Contains(token, "version lab") {
			if !strings.Contains(out, token) || diag != "" {
				t.Fatalf("%q %q", out, diag)
			}
		} else if out != "" || !strings.Contains(diag, token) || strings.Contains(diag, "Listen:") || strings.Contains(diag, "PostgreSQL") {
			t.Fatalf("%q %q", out, diag)
		}
		if token == "" && diag != "" {
			t.Fatalf("expected filtered log: %q", diag)
		}
		if code == 2 && strings.Count(diag, "\n") != 1 {
			t.Fatalf("duplicate usage %q", diag)
		}
	}
	run("invalid", 0, "bescom version lab", "--version")
	run("invalid", 2, "incorrect usage", "webb")
	run("invalid", 2, "incorrect usage", "web", "--bad")
	run("production", 1, "app.production.ini")
	if err := os.Mkdir(filepath.Join(root, "conf"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"app.ini", "app.production.ini"} {
		if err := os.WriteFile(filepath.Join(root, "conf", name), []byte("[log]\nLEVEL=info\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run("local", 0, "Application initialization completed")
	run("production", 0, "app.production.ini", "web")
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("LOG_LEVEL=error\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run("local", 0, "")
}
