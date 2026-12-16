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

var errLimit = errors.New("output exceeds 64 KiB")

type workspace struct {
	dir  string
	root *os.File
}

func openWorkspace(dir string) (*workspace, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}

	fd, err := syscall.Open(
		abs,
		syscall.O_RDONLY|
			syscall.O_DIRECTORY|
			syscall.O_NOFOLLOW|
			syscall.O_CLOEXEC,
		0,
	)
	if err != nil {
		return nil, err
	}

	return &workspace{
		dir:  abs,
		root: os.NewFile(uintptr(fd), "projects-root"),
	}, nil
}

func (w *workspace) Close() error {
	return w.root.Close()
}

func validPath(name string) bool {
	if name == "." ||
		len(name) > 4096 ||
		!fs.ValidPath(name) ||
		strings.ContainsAny(name, "\\:\x00\r\n") {
		return false
	}

	for _, part := range strings.Split(name, "/") {
		lower := strings.ToLower(part)

		if lower == ".env.example" ||
			lower == ".env-example" ||
			lower == ".gitignore" {
			continue
		}

		if strings.HasPrefix(part, ".") ||
			strings.Contains(lower, "secret") ||
			strings.Contains(lower, "credential") {
			return false
		}

		switch lower {
		case "node_modules", "vendor", "bin", "dist",
			"id_rsa", "id_ed25519", "id_ecdsa":
			return false
		}

		switch path.Ext(lower) {
		case ".pem", ".key", ".p12", ".pfx", ".jks",
			".kdbx", ".sqlite", ".sqlite3", ".db", ".dump":
			return false
		}
	}

	return true
}

func validProject(name string) bool {
	return validPath(name) &&
		!strings.Contains(name, "/")
}

func (w *workspace) openPath(
	name string,
	directory bool,
) (*os.File, error) {
	if !validPath(name) {
		return nil, errors.New("path is not allowed")
	}

	parts := strings.Split(name, "/")
	rootFD := int(w.root.Fd())
	dirFD := rootFD

	for i, part := range parts {
		flags := syscall.O_RDONLY |
			syscall.O_CLOEXEC |
			syscall.O_NOFOLLOW |
			syscall.O_NONBLOCK

		if i < len(parts)-1 || directory {
			flags |= syscall.O_DIRECTORY
		}

		fd, err := syscall.Openat(dirFD, part, flags, 0)

		if dirFD != rootFD {
			_ = syscall.Close(dirFD)
		}

		if err != nil {
			return nil, errors.New(
				"path unavailable or symlink denied",
			)
		}

		dirFD = fd
	}

	return os.NewFile(uintptr(dirFD), name), nil
}

func (w *workspace) openProject(
	project string,
) (*os.File, error) {
	if !validProject(project) {
		return nil, errors.New("invalid project name")
	}

	return w.openPath(project, true)
}

// Project discovery.

func (w *workspace) listProjects() ([]string, error) {
	fd, err := syscall.Openat(
		int(w.root.Fd()),
		".",
		syscall.O_RDONLY|
			syscall.O_DIRECTORY|
			syscall.O_CLOEXEC,
		0,
	)
	if err != nil {
		return nil, err
	}

	dir := os.NewFile(uintptr(fd), "projects")
	defer dir.Close()

	var projects []string
	size := 0

	for {
		entries, err := dir.ReadDir(128)

		for _, entry := range entries {
			if !entry.IsDir() ||
				!validProject(entry.Name()) {
				continue
			}

			size += len(entry.Name()) + 1
			if size > maxOutput {
				return nil, errLimit
			}

			projects = append(projects, entry.Name())
		}

		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
	}

	sort.Strings(projects)

	return projects, nil
}

// Directory discovery.

type fileEntry struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	IsDirectory bool   `json:"isDirectory"`
	Size        int64  `json:"size"`
}

func (w *workspace) listFiles(
	project string,
	directory string,
) ([]fileEntry, error) {
	if !validProject(project) {
		return nil, errors.New("invalid project")
	}

	name := project

	if directory != "" && directory != "." {
		if !validPath(directory) {
			return nil, errors.New("invalid directory")
		}
		name += "/" + directory
	}

	dir, err := w.openPath(name, true)
	if err != nil {
		return nil, err
	}
	defer dir.Close()

	var result []fileEntry
	size := 0

	for {
		entries, err := dir.ReadDir(128)

		for _, entry := range entries {
			if entry.Type()&os.ModeSymlink != 0 {
				continue
			}

			relative := entry.Name()

			if directory != "" && directory != "." {
				relative = directory + "/" + relative
			}

			if !validPath(relative) {
				continue
			}

			file, openErr := w.openPath(
				project+"/"+relative,
				entry.IsDir(),
			)
			if openErr != nil {
				continue
			}

			info, statErr := file.Stat()
			file.Close()

			if statErr != nil {
				continue
			}

			if !info.IsDir() &&
				!info.Mode().IsRegular() {
				continue
			}

			size += len(relative) + len(entry.Name()) + 128
			if size > maxOutput {
				return nil, errLimit
			}

			result = append(result, fileEntry{
				Name:        entry.Name(),
				Path:        relative,
				IsDirectory: info.IsDir(),
				Size:        info.Size(),
			})
		}

		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Path < result[j].Path
	})

	return result, nil
}

// Read source from any project within the root.

func (w *workspace) readSource(
	project string,
	name string,
) (string, error) {
	if !validProject(project) || !validPath(name) {
		return "", errors.New("invalid project or path")
	}

	file, err := w.openPath(project+"/"+name, false)
	if err != nil {
		return "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", errors.New(
			"only regular files are readable",
		)
	}

	if info.Size() > maxOutput {
		return "", errLimit
	}

	data, err := io.ReadAll(
		io.LimitReader(file, maxOutput+1),
	)
	if err != nil {
		return "", err
	}

	if len(data) > maxOutput {
		return "", errLimit
	}

	if !utf8.Valid(data) ||
		bytes.IndexByte(data, 0) >= 0 {
		return "", errors.New(
			"only UTF-8 text is readable",
		)
	}

	return string(data), nil
}

// Bounded command output.

type boundedBuffer struct {
	buf bytes.Buffer
}

func (b *boundedBuffer) Write(
	p []byte,
) (int, error) {
	if len(p) > maxOutput-b.buf.Len() {
		return 0, errLimit
	}

	return b.buf.Write(p)
}

// Execute internal, fixed Git read operations.

func gitCommand(
	ctx context.Context,
	dir *os.File,
	args ...string,
) (string, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		8*time.Second,
	)
	defer cancel()

	fixed := []string{
		"--no-pager",
		"--no-optional-locks",
		"--literal-pathspecs",
		"-c", "core.fsmonitor=false",
		"-c", "core.hooksPath=/dev/null",
		"-c", "core.untrackedCache=false",
	}

	cmd := exec.CommandContext(
		ctx,
		"git",
		append(fixed, args...)...,
	)

	// Use the already-opened directory instead of resolving
	// a caller-provided filesystem path again.
	cmd.ExtraFiles = []*os.File{dir}
	cmd.Dir = fmt.Sprintf("/proc/self/fd/%d", dir.Fd())

	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"LANG=C",
		"LC_ALL=C",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_PAGER=cat",
	}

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

		return "", errors.New("Git read failed")
	}

	if !utf8.Valid(out.buf.Bytes()) {
		return "", errors.New("invalid Git output")
	}

	return out.buf.String(), nil
}

func (w *workspace) git(
	ctx context.Context,
	project string,
	args ...string,
) (string, error) {
	dir, err := w.openProject(project)
	if err != nil {
		return "", err
	}
	defer dir.Close()

	top, err := gitCommand(
		ctx,
		dir,
		"rev-parse",
		"--show-toplevel",
	)
	if err != nil {
		return "", err
	}

	expected := filepath.Join(w.dir, project)

	if strings.TrimSpace(top) != expected {
		return "", errors.New(
			"project is not a Git checkout root",
		)
	}

	return gitCommand(ctx, dir, args...)
}

// Git status.

type statusResult struct {
	Project string `json:"project"`
	Head    string `json:"head"`
	Status  string `json:"status"`
	Scope   string `json:"scope"`
}

func (w *workspace) status(
	ctx context.Context,
	project string,
) (statusResult, error) {
	head, err := w.git(
		ctx,
		project,
		"rev-parse",
		"HEAD",
	)
	if err != nil {
		return statusResult{}, err
	}

	status, err := w.git(
		ctx,
		project,
		"status",
		"--porcelain=v1",
		"-z",
		"--branch",
		"--no-renames",
		"--untracked-files=all",
	)
	if err != nil {
		return statusResult{}, err
	}

	var lines []string

	for _, item := range strings.Split(status, "\x00") {
		if strings.HasPrefix(item, "## ") {
			lines = append(lines, item)
			continue
		}

		if len(item) >= 4 && validPath(item[3:]) {
			lines = append(
				lines,
				item[:3]+fmt.Sprintf("%q", item[3:]),
			)
		}
	}

	return statusResult{
		Project: project,
		Head:    strings.TrimSpace(head),
		Status:  strings.Join(lines, "\n"),
		Scope:   "project status excluding restricted paths; non-atomic observation",
	}, nil
}

// Git diff for a single source file.

func (w *workspace) diff(
	ctx context.Context,
	project string,
	name string,
) (string, error) {
	if !validProject(project) || !validPath(name) {
		return "", errors.New("invalid project or path")
	}

	index, err := w.git(
		ctx,
		project,
		"ls-files",
		"-z",
		"--",
		name,
	)
	if err != nil {
		return "", err
	}

	for _, entry := range strings.Split(index, "\x00") {
		if entry != "" && entry != name {
			return "", errors.New(
				"directory diff is not allowed",
			)
		}
	}

	tree, err := w.git(
		ctx,
		project,
		"ls-tree",
		"-z",
		"HEAD",
		"--",
		name,
	)
	if err != nil {
		return "", err
	}

	for _, entry := range strings.Split(tree, "\x00") {
		if entry == "" {
			continue
		}

		meta, file, ok := strings.Cut(entry, "\t")

		if !ok ||
			file != name ||
			!(strings.HasPrefix(meta, "100644 blob ") ||
				strings.HasPrefix(meta, "100755 blob ")) {
			return "", errors.New(
				"not a regular source file",
			)
		}
	}

	// Check the current working-tree path when it exists.
	file, err := w.openPath(project+"/"+name, false)

	if err == nil {
		info, statErr := file.Stat()
		file.Close()

		if statErr != nil || !info.Mode().IsRegular() {
			return "", errors.New("invalid working-tree file")
		}
	} else if _, statErr := os.Lstat(
		filepath.Join(w.dir, project, name),
	); !errors.Is(statErr, os.ErrNotExist) {
		return "", errors.New("working-tree path denied")
	}

	return w.git(
		ctx,
		project,
		"diff",
		"--no-ext-diff",
		"--no-textconv",
		"--no-color",
		"--no-renames",
		"--ignore-submodules=all",
		"HEAD",
		"--",
		name,
	)
}

// Git commit history.

func (w *workspace) log(
	ctx context.Context,
	project string,
) (string, error) {
	return w.git(
		ctx,
		project,
		"log",
		"-20",
		"--format=%h %ad %s",
		"--date=short",
	)
}
