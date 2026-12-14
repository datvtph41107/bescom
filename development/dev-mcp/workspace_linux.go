package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

const maxOutput = 64 * 1024

var errLimit = errors.New("output exceeds 64 KiB; select a smaller file")

type workspace struct {
	dir     string
	root    *os.File
	allowed map[string]bool
	paths   []string
}

// The operator, not the MCP caller, chooses each readable path at startup.
func validSource(name string) bool {
	if len(name) > 256 || !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\:\x00\r\n") {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		lower := strings.ToLower(part)
		if strings.HasPrefix(part, ".") || strings.Contains(lower, "secret") || strings.Contains(lower, "credential") {
			return false
		}
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".go", ".mod", ".sum", ".md", ".sql", ".ts", ".tsx", ".js", ".jsx", ".css", ".html":
		return true
	}
	return false
}

func openWorkspace(ctx context.Context, dir string, paths []string) (*workspace, error) {
	if len(paths) == 0 || len(paths) > 64 {
		return nil, errors.New("approve 1 to 64 exact source paths with -allow")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	w := &workspace{dir: abs, allowed: map[string]bool{}}
	for _, name := range paths {
		if !validSource(name) {
			return nil, fmt.Errorf("invalid approved source path: %q", name)
		}
		if !w.allowed[name] {
			w.allowed[name] = true
			w.paths = append(w.paths, name)
		}
	}
	sort.Strings(w.paths)
	top, err := w.git(ctx, "rev-parse", "--show-toplevel")
	if err != nil || strings.TrimSpace(top) != abs {
		return nil, errors.New("root must be the Git checkout root")
	}
	fd, err := syscall.Open(abs, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	w.root = os.NewFile(uintptr(fd), "workspace-root")
	return w, nil
}

func (w *workspace) Close() error { return w.root.Close() }

func (w *workspace) approved(name string) error {
	if !w.allowed[name] {
		return errors.New("path is not explicitly approved")
	}
	return nil
}

// Linux dirfd traversal: never follow symlinks, including intermediate components.
// O_NONBLOCK avoids hanging on a FIFO; only ordinary regular files are returned.
func (w *workspace) readSource(name string) (string, error) {
	if err := w.approved(name); err != nil {
		return "", err
	}
	parts := strings.Split(name, "/")
	dir := int(w.root.Fd())
	for i, part := range parts {
		flags := syscall.O_RDONLY | syscall.O_CLOEXEC | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
		if i < len(parts)-1 {
			flags |= syscall.O_DIRECTORY
		}
		fd, err := syscall.Openat(dir, part, flags, 0)
		if dir != int(w.root.Fd()) {
			_ = syscall.Close(dir)
		}
		if err != nil {
			return "", errors.New("approved path unavailable or symlink denied")
		}
		dir = fd
	}
	f := os.NewFile(uintptr(dir), name)
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", errors.New("only regular files are readable")
	}
	if info.Size() > maxOutput {
		return "", errLimit
	}
	data, err := io.ReadAll(io.LimitReader(f, maxOutput+1))
	if err != nil {
		return "", errors.New("read failed")
	}
	if len(data) > maxOutput {
		return "", errLimit
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return "", errors.New("only UTF-8 source text is readable")
	}
	return string(data), nil
}

type boundedBuffer struct{ buf bytes.Buffer }

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if len(p) > maxOutput-b.buf.Len() {
		return 0, errLimit
	}
	return b.buf.Write(p)
}

// No shell, no caller-provided Git arguments, no optional index writes.
// Trust boundary: the operator's own Git checkout/configuration is trusted.
func (w *workspace) git(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	fixed := []string{"--no-pager", "--no-optional-locks", "--literal-pathspecs", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null", "-c", "core.untrackedCache=false"}
	cmd := exec.CommandContext(ctx, "git", append(fixed, args...)...)
	cmd.Dir = w.dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "LANG=C", "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_PAGER=cat"}
	var out boundedBuffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if errors.Is(err, errLimit) {
			return "", errLimit
		}
		return "", errors.New("Git read failed; check the local checkout")
	}
	if !utf8.Valid(out.buf.Bytes()) {
		return "", errors.New("Git output is not UTF-8")
	}
	return out.buf.String(), nil
}

type statusResult struct {
	Head          string   `json:"head"`
	Status        string   `json:"status"`
	ApprovedPaths []string `json:"approvedPaths"`
	Scope         string   `json:"scope"`
}

func (w *workspace) status(ctx context.Context) (statusResult, error) {
	head, err := w.git(ctx, "rev-parse", "HEAD")
	if err != nil {
		return statusResult{}, err
	}
	status, err := w.git(ctx, append([]string{"status", "--porcelain=v1", "-z", "--branch", "--no-renames", "--untracked-files=all", "--"}, w.paths...)...)
	if err != nil {
		return statusResult{}, err
	}
	// A literal Git pathspec can also select descendants of a directory. Never
	// expose those: only return entries whose exact path the operator approved.
	var lines []string
	for _, item := range strings.Split(status, "\x00") {
		if strings.HasPrefix(item, "## ") {
			lines = append(lines, item)
			continue
		}
		if len(item) >= 4 && w.allowed[item[3:]] {
			lines = append(lines, item[:3]+fmt.Sprintf("%q", item[3:]))
		}
	}
	return statusResult{Head: strings.TrimSpace(head), Status: strings.Join(lines, "\n"), ApprovedPaths: w.paths, Scope: "approved paths only; non-atomic HEAD and status observations"}, nil
}

func (w *workspace) diff(ctx context.Context, name string) (string, error) {
	if err := w.approved(name); err != nil {
		return "", err
	}
	// Guard against pathspec directory expansion in the index or HEAD.
	index, err := w.git(ctx, "ls-files", "-z", "--", name)
	if err != nil {
		return "", err
	}
	for _, entry := range strings.Split(index, "\x00") {
		if entry != "" && entry != name {
			return "", errors.New("directory path is not readable")
		}
	}
	tree, err := w.git(ctx, "ls-tree", "-z", "HEAD", "--", name)
	if err != nil {
		return "", err
	}
	for _, entry := range strings.Split(tree, "\x00") {
		if entry == "" {
			continue
		}
		meta, file, ok := strings.Cut(entry, "\t")
		if !ok || file != name || !(strings.HasPrefix(meta, "100644 blob ") || strings.HasPrefix(meta, "100755 blob ")) {
			return "", errors.New("HEAD path is not a regular source file")
		}
	}
	return w.git(ctx, "diff", "--no-ext-diff", "--no-textconv", "--no-color", "--no-renames", "--ignore-submodules=all", "HEAD", "--", name)
}
