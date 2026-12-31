package log

import (
	"errors"
	"io"
	"testing"
)

type testOption func() (EventWriter, error)

func (o testOption) open(string, WriterMode) (EventWriter, error) { return o() }

func TestManagerSharedWriter(t *testing.T) {
	closed := 0
	shared := EventWriter{
		Name: "debug-file", Mode: WriterMode{Level: DEBUG}, Output: io.Discard,
		closeOutput: func() error { closed++; return nil },
	}
	m := NewManager()
	opened := 0
	opt := testOption(func() (EventWriter, error) { opened++; return shared, nil })
	if _, err := m.NewSharedWriter("debug-file", shared.Mode, opt); err != nil {
		t.Fatal(err)
	}
	if _, err := m.NewSharedWriter("debug-file", shared.Mode, opt); err == nil {
		t.Fatal("duplicate writer accepted")
	}
	for _, name := range []string{"router", "database"} {
		w, ok := m.GetSharedWriter("debug-file")
		if !ok {
			t.Fatal("missing shared writer")
		}
		m.GetLogger(name).ReplaceAllWriters(w)
	}
	if opened != 1 {
		t.Fatalf("opened %d times", opened)
	}
	router, database := m.GetLogger("router"), m.GetLogger("database")
	if router == database || router != m.GetLogger("router") {
		t.Fatal("expected one logger instance per configured name")
	}
	if router.GetLevel() != DEBUG || database.GetLevel() != DEBUG || m.GetLogger("access").GetLevel() != NONE {
		t.Fatal("unexpected thresholds")
	}
	if err := m.Close(); err != nil || closed != 1 {
		t.Fatalf("shared writer closed %d times, error %v", closed, err)
	}
}

func TestManagerCloseReportsAllFailures(t *testing.T) {
	first, second := errors.New("first"), errors.New("second")
	m := NewManager()
	for name, failure := range map[string]error{"a": first, "b": second} {
		_, err := m.NewSharedWriter(name, WriterMode{}, testOption(func() (EventWriter, error) {
			return EventWriter{closeOutput: func() error { return failure }}, nil
		}))
		if err != nil {
			t.Fatal(err)
		}
	}
	err := m.Close()
	if !errors.Is(err, first) || !errors.Is(err, second) {
		t.Fatalf("lost close error: %v", err)
	}
}
