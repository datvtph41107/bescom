package log

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"testing"
)

type duringFormat func() string

func (f duringFormat) String() string { return f() }

func TestReplaceAllWritersKeepsOneSetPerEvent(t *testing.T) {
	var old, next bytes.Buffer
	first := EventWriter{Name: "old", Mode: WriterMode{Level: DEBUG}, Output: &old}
	second := EventWriter{Name: "next", Mode: WriterMode{Level: WARN}, Output: &next}
	l := NewLoggerWithWriters(first)
	l.Debug("%s", duringFormat(func() string {
		l.ReplaceAllWriters(second)
		return "in-flight"
	}))
	if !strings.Contains(old.String(), "in-flight") || next.Len() != 0 || l.GetLevel() != WARN {
		t.Fatalf("old=%q next=%q level=%v", old.String(), next.String(), l.GetLevel())
	}
	l.Info("filtered")
	l.Warn("new-event")
	if !strings.Contains(next.String(), "new-event") || strings.Contains(next.String(), "filtered") {
		t.Fatalf("new output: %q", next.String())
	}
	l.ReplaceAllWriters()
	l.Error("off")
	if l.GetLevel() != NONE || strings.Contains(next.String(), "off") {
		t.Fatal("empty writer set must disable logging")
	}
}

func TestReplaceDoesNotCloseSharedWriter(t *testing.T) {
	var out bytes.Buffer
	closed := 0
	w := EventWriter{Name: "shared", Mode: WriterMode{Level: INFO}, Output: &out, closeOutput: func() error { closed++; return nil }}
	m := NewManager()
	shared, err := m.NewSharedWriter("shared", w.Mode, testOption(func() (EventWriter, error) { return w, nil }))
	if err != nil {
		t.Fatal(err)
	}
	m.GetLogger("router").ReplaceAllWriters(shared)
	m.GetLogger("database").ReplaceAllWriters(shared)
	m.GetLogger("router").ReplaceAllWriters()
	m.GetLogger("database").Info("still-open")
	if closed != 0 || !strings.Contains(out.String(), "still-open") {
		t.Fatal("shared writer was lost")
	}
	if err := m.Close(); err != nil || closed != 1 {
		t.Fatalf("closed %d times: %v", closed, err)
	}
}

func TestConcurrentLookupAndReplace(t *testing.T) {
	m := NewManager()
	w := EventWriter{Name: "discard", Mode: WriterMode{Level: INFO}, Output: io.Discard}
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for range 200 {
				m.GetLogger("router").Info("concurrent")
			}
		})
	}
	wg.Go(func() {
		l := m.GetLogger("router")
		for range 200 {
			l.ReplaceAllWriters(w)
			l.ReplaceAllWriters()
		}
	})
	wg.Wait()
}
