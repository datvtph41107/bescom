package log

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsoleCloseLeavesStderrOpen(t *testing.T) {
	// Substitute a pipe so a regression cannot close the test process's stderr.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	original := os.Stderr
	os.Stderr = w
	console := NewEventWriterConsole("console", WriterMode{Level: INFO})
	os.Stderr = original
	if console.Output != w {
		t.Fatal("console did not use stderr")
	}
	if err := console.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "ok"); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 2)
	if _, err := io.ReadFull(r, buf); err != nil || string(buf) != "ok" {
		t.Fatalf("stderr after Close: %q, %v", buf, err)
	}
}

func TestSharedFileWriter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "debug.log")
	mode := WriterMode{Level: DEBUG}
	writer, err := NewEventWriterFile("debug-file", mode, path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	router := NewLoggerWithWriters(writer)
	database := NewLoggerWithWriters(writer)
	router.Log(0, Event{Level: DEBUG}, "router-event")
	database.Log(0, Event{Level: INFO}, "database-event")

	// The loggers have finished. Close copies concurrently, as a regression
	// check that the close guard itself was not copied.
	results := make(chan error, 2)
	for range 2 {
		go func(copy EventWriter) { results <- copy.Close() }(writer)
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if _, err := writer.Output.Write([]byte("late")); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("write after close: %v", err)
	}

	reopened, err := NewEventWriterFile("debug-file", mode, path)
	if err != nil {
		t.Fatal(err)
	}
	NewLoggerWithWriters(reopened).Log(0, Event{Level: DEBUG}, "after-restart")
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	want := []string{"router-event", "database-event", "after-restart"}
	if len(lines) != len(want) {
		t.Fatalf("unexpected file: %s", data)
	}
	for i, msg := range want {
		if !strings.HasSuffix(lines[i], msg) {
			t.Fatalf("line %d: %q, want suffix %q", i, lines[i], msg)
		}
	}
}

func TestFileWriterOpenFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "debug.log")
	_, err := NewEventWriterFile("debug-file", WriterMode{Level: DEBUG}, path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing directory: %v", err)
	}
}
