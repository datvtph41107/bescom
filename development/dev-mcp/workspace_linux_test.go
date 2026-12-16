//go:build linux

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

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir = dir

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func put(t *testing.T, dir, name, data string) {
	t.Helper()

	filename := filepath.Join(dir, name)

	if err := os.MkdirAll(
		filepath.Dir(filename),
		0700,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filename,
		[]byte(data),
		0600,
	); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) (*workspace, string) {
	t.Helper()

	root := t.TempDir()
	dir := filepath.Join(root, "bescom")

	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}

	runGit(t, dir, "init", "-b", "dev")

	put(t, dir, "router.go", "package web\n")
	put(t, dir, "other.go", "package web\n")

	runGit(t, dir, "add", "router.go", "other.go")

	runGit(
		t,
		dir,
		"-c", "user.name=Fixture",
		"-c", "user.email=fixture@example.invalid",
		"commit", "-m", "fixture",
	)

	put(
		t,
		root,
		"gitea/modules/web/router.go",
		"package web\n",
	)

	w, err := openWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = w.Close()
	})

	return w, dir
}

func TestListProjects(t *testing.T) {
	w, _ := fixture(t)

	projects, err := w.listProjects()
	if err != nil {
		t.Fatal(err)
	}

	if len(projects) != 2 ||
		projects[0] != "bescom" ||
		projects[1] != "gitea" {
		t.Fatalf("unexpected projects: %v", projects)
	}

	put(t, w.dir, "new-project/main.go", "package main")

	projects, err = w.listProjects()
	if err != nil {
		t.Fatal(err)
	}

	if len(projects) != 3 {
		t.Fatalf("new project not discovered: %v", projects)
	}
}

func TestListFiles(t *testing.T) {
	w, dir := fixture(t)

	put(t, dir, ".env", "secret fixture")
	put(t, dir, "modules/web/router.go", "package web")

	files, err := w.listFiles("bescom", "")
	if err != nil {
		t.Fatal(err)
	}

	var foundRouter bool
	var foundModules bool

	for _, file := range files {
		switch file.Name {
		case ".env", ".git":
			t.Fatal("restricted entry exposed")

		case "router.go":
			foundRouter = true

		case "modules":
			foundModules = file.IsDirectory
		}
	}

	if !foundRouter || !foundModules {
		t.Fatal("expected project entries")
	}

	files, err = w.listFiles("bescom", "modules/web")
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 1 ||
		files[0].Path != "modules/web/router.go" {
		t.Fatalf("unexpected files: %v", files)
	}
}

func TestReadScope(t *testing.T) {
	w, dir := fixture(t)

	put(t, dir, ".env", "secret fixture")
	put(t, dir, "modules/web/router.go", "package web\n")

	for _, name := range []string{
		"router.go",
		"other.go",
		"modules/web/router.go",
	} {
		got, err := w.readSource("bescom", name)

		if err != nil || got != "package web\n" {
			t.Fatal(name, got, err)
		}
	}

	got, err := w.readSource(
		"gitea",
		"modules/web/router.go",
	)

	if err != nil || got != "package web\n" {
		t.Fatal(got, err)
	}

	for _, name := range []string{
		".env",
		"../router.go",
		"../gitea/modules/web/router.go",
		"/etc/passwd",
	} {
		if _, err := w.readSource(
			"bescom",
			name,
		); err == nil {
			t.Fatal("unexpected access", name)
		}
	}

	if _, err := w.readSource(
		"../outside",
		"router.go",
	); err == nil {
		t.Fatal("invalid project accepted")
	}
}

func TestSymlinkAndSpecialFile(t *testing.T) {
	w, dir := fixture(t)

	outside := t.TempDir()
	put(t, outside, "router.go", "outside fixture")

	if err := os.Symlink(
		filepath.Join(outside, "router.go"),
		filepath.Join(dir, "linked.go"),
	); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(
		outside,
		filepath.Join(dir, "linked"),
	); err != nil {
		t.Fatal(err)
	}

	if err := syscall.Mkfifo(
		filepath.Join(dir, "fifo.go"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{
		"linked.go",
		"linked/router.go",
		"fifo.go",
	} {
		if _, err := w.readSource(
			"bescom",
			name,
		); err == nil {
			t.Fatal("unexpected access", name)
		}
	}

	if err := os.Symlink(
		outside,
		filepath.Join(w.dir, "linked-project"),
	); err != nil {
		t.Fatal(err)
	}

	if _, err := w.readSource(
		"linked-project",
		"router.go",
	); err == nil {
		t.Fatal("symlink project accepted")
	}
}

func TestOutputLimit(t *testing.T) {
	w, dir := fixture(t)

	put(
		t,
		dir,
		"big.go",
		strings.Repeat("a", maxOutput+1),
	)

	if _, err := w.readSource(
		"bescom",
		"big.go",
	); err == nil {
		t.Fatal("expected read limit")
	}

	put(
		t,
		dir,
		"router.go",
		strings.Repeat("a", maxOutput+1),
	)

	if _, err := w.diff(
		context.Background(),
		"bescom",
		"router.go",
	); err == nil {
		t.Fatal("expected diff limit")
	}
}

func TestGitScope(t *testing.T) {
	w, dir := fixture(t)

	ctx := context.Background()

	put(t, dir, "router.go", "package web\n// change\n")
	put(t, dir, "other.go", "package web\n// other change\n")
	put(t, dir, ".env", "secret fixture")

	s, err := w.status(ctx, "bescom")
	if err != nil {
		t.Fatal(err)
	}

	if len(s.Head) != 40 ||
		!strings.Contains(s.Status, "router.go") ||
		!strings.Contains(s.Status, "other.go") ||
		strings.Contains(s.Status, ".env") {
		t.Fatal(s)
	}

	d, err := w.diff(ctx, "bescom", "router.go")

	if err != nil || !strings.Contains(d, "// change") {
		t.Fatal(d, err)
	}

	d, err = w.diff(ctx, "bescom", "other.go")

	if err != nil || !strings.Contains(d, "// other change") {
		t.Fatal(d, err)
	}

	if _, err := w.diff(
		ctx,
		"bescom",
		".env",
	); err == nil {
		t.Fatal("restricted diff allowed")
	}

	history, err := w.log(ctx, "bescom")

	if err != nil || !strings.Contains(history, "fixture") {
		t.Fatal(history, err)
	}

	if _, err := w.status(ctx, "gitea"); err == nil {
		t.Fatal("non-Git project accepted for Git operation")
	}
}

func TestPathPolicy(t *testing.T) {
	for _, name := range []string{
		".git/config",
		".env",
		"../router.go",
		"modules//router.go",
		"secret.go",
		"foo/credentials.go",
		"/router.go",
		"foo\\router.go",
		"db.dump",
		"private.pem",
		"id_rsa",
		"node_modules/index.js",
	} {
		if validPath(name) {
			t.Fatal("unexpected allowed path", name)
		}
	}

	for _, name := range []string{
		"modules/web/router.go",
		"Makefile",
		"go.mod",
		".env.example",
		".gitignore",
	} {
		if !validPath(name) {
			t.Fatal("expected valid path", name)
		}
	}
}

func TestDirectoryPathspec(t *testing.T) {
	w, dir := fixture(t)

	put(t, dir, "big.go/child.go", "package hidden\n")

	runGit(t, dir, "add", "big.go/child.go")

	if _, err := w.diff(
		context.Background(),
		"bescom",
		"big.go",
	); err == nil {
		t.Fatal("directory diff allowed")
	}
}
