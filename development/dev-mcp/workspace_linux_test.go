package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func fixture(t *testing.T) (*workspace, string) {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-b", "dev")
	if err := os.WriteFile(filepath.Join(dir, "router.go"), []byte("package web\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.go"), []byte("package web\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "router.go", "other.go")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-m", "fixture")
	w, err := openWorkspace(context.Background(), dir, []string{"router.go", "modules/web/router.go", "linked.go", "linked/router.go", "big.go", "fifo.go"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w, dir
}
func put(t *testing.T, dir, name, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestReadScope(t *testing.T) {
	w, dir := fixture(t)
	put(t, dir, ".env", "secret fixture")
	if err := os.MkdirAll(filepath.Join(dir, "modules/web"), 0700); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "modules/web/router.go", "package web\n")
	for _, name := range []string{"router.go", "modules/web/router.go"} {
		if got, err := w.readSource(name); err != nil || got != "package web\n" {
			t.Fatal(name, got, err)
		}
	}
	for _, name := range []string{".env", "../router.go", "other.go", "/etc/passwd"} {
		if _, err := w.readSource(name); err == nil {
			t.Fatal("unexpected access", name)
		}
	}
}
func TestSymlinkAndSpecialFile(t *testing.T) {
	w, dir := fixture(t)
	outside := t.TempDir()
	put(t, outside, "router.go", "outside fixture")
	if err := os.Symlink(filepath.Join(outside, "router.go"), filepath.Join(dir, "linked.go")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "linked")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "fifo.go"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"linked.go", "linked/router.go", "fifo.go"} {
		if _, err := w.readSource(name); err == nil {
			t.Fatal("unexpected access", name)
		}
	}
}
func TestOutputLimit(t *testing.T) {
	w, dir := fixture(t)
	put(t, dir, "big.go", strings.Repeat("a", maxOutput+1))
	if _, err := w.readSource("big.go"); err == nil {
		t.Fatal("expected limit")
	}
	put(t, dir, "router.go", strings.Repeat("a", maxOutput+1))
	if _, err := w.diff(context.Background(), "router.go"); err == nil {
		t.Fatal("expected diff limit")
	}
}
func TestGitScope(t *testing.T) {
	w, dir := fixture(t)
	put(t, dir, "router.go", "package web\n// approved change\n")
	put(t, dir, "other.go", "package web\n// unapproved change\n")
	put(t, dir, ".env", "secret fixture")
	s, err := w.status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Head) != 40 || !strings.Contains(s.Status, "router.go") || strings.Contains(s.Status, "other.go") || strings.Contains(s.Status, ".env") {
		t.Fatal(s)
	}
	d, err := w.diff(context.Background(), "router.go")
	if err != nil || !strings.Contains(d, "approved change") || strings.Contains(d, "unapproved change") {
		t.Fatal(d, err)
	}
	if _, err := w.diff(context.Background(), "other.go"); err == nil {
		t.Fatal("unapproved diff")
	}
}
func TestPathPolicy(t *testing.T) {
	for _, name := range []string{".git/config", ".env", "../router.go", "modules//router.go", "secret.go", "foo/credentials.go", "/router.go", "foo\\router.go", "db.dump"} {
		if validSource(name) {
			t.Fatal("unexpected approved path", name)
		}
	}
	if !validSource("modules/web/router.go") {
		t.Fatal("expected valid path")
	}
}

func TestDirectoryPathspec(t *testing.T) {
	w, dir := fixture(t)
	if err := os.Mkdir(filepath.Join(dir, "big.go"), 0700); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "big.go/child.go", "package hidden\n")
	cmd := exec.Command("git", "add", "big.go/child.go")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	s, err := w.status(context.Background())
	if err != nil || strings.Contains(s.Status, "child.go") {
		t.Fatal(s, err)
	}
	if _, err := w.diff(context.Background(), "big.go"); err == nil {
		t.Fatal("directory diff allowed")
	}
}
