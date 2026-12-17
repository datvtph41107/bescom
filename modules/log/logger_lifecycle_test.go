package log

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/datvtph41107/bescom/modules/util"
	"io/fs"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func target(name string, level Level) (*EventWriterBaseImpl, *bytes.Buffer) {
	buf := new(bytes.Buffer)
	b := NewEventWriterBase(name, "memory", WriterMode{Level: level, BufferLen: 1024, Flags: FlagsFromBits(Llevelinitial)})
	b.OutputWriteCloser = util.NopCloser{Writer: buf}
	return b, buf
}

func await(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker or producer blocked")
	}
}

func TestLifecycle(t *testing.T) {
	a, s := target("console", INFO)
	b, e := target("errors", ERROR)
	b.Mode.StacktraceLevel = FATAL
	b.Mode.Colorize = true
	l := NewLoggerWithWriters(t.Context(), "api", a)
	defer l.Close()
	l.Log(0, &Event{Level: INFO}, "one")
	l.AddWriters(b)
	l.AddWriters(b)
	if l.GetLevel() != INFO || l.mode.StacktraceLevel != FATAL || !l.mode.Colorize {
		t.Fatal("bad aggregate")
	}
	l.Log(0, &Event{Level: ERROR}, "two")
	if err := l.RemoveWriter("console"); err != nil {
		t.Fatal(err)
	}
	if l.GetLevel() != ERROR {
		t.Fatal(l.GetLevel())
	}
	if err := l.RemoveWriter("console"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	l.Log(0, &Event{Level: WARN}, "filtered")
	c, s2 := target("console", DEBUG)
	l.ReplaceAllWriters(c)
	if l.GetLevel() != DEBUG || l.mode.Colorize || l.mode.StacktraceLevel != NONE {
		t.Fatal("stale aggregate")
	}
	l.Log(0, &Event{Level: DEBUG}, "three")
	l.ReplaceAllWriters()
	if l.GetLevel() != NONE {
		t.Fatal(l.GetLevel())
	}
	if s.String() != "[I] one\n[E] two\n" || !strings.Contains(e.String(), "two") || strings.Contains(e.String(), "filtered") || s2.String() != "[D] three\n" {
		t.Fatal(s, e, s2)
	}
	t.Logf("old=%q errors=%q new=%q", s, e, s2)
}

func TestReplacedDuringFormat(t *testing.T) {
	old, first := target("console", INFO)
	next, second := target("console", INFO)
	entered, release := make(chan struct{}), make(chan struct{})
	old.FormatMessage = func(_ *WriterMode, _ *Event, _ string, _ ...any) []byte {
		close(entered)
		<-release
		return []byte("stale")
	}
	l := NewLoggerWithWriters(t.Context(), "api", old)
	defer l.Close()
	done := make(chan struct{})
	go func() { defer close(done); l.Log(0, &Event{Level: INFO}, "stale") }()
	await(t, entered)
	swapped := make(chan struct{})
	go func() { defer close(swapped); l.AddWriters(next) }()
	await(t, swapped)
	await(t, old.stopped)
	close(release)
	await(t, done)
	l.Log(0, &Event{Level: INFO}, "fresh")
	l.Close()
	if first.Len() != 0 || second.String() != "[I] fresh\n" || old.Dropped() != 0 {
		t.Fatal(first, second)
	}
	t.Logf("old=%q new=%q overflow=%d", first, second, old.Dropped())
}

func mustPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected ownership check")
		}
	}()
	fn()
}

func TestOwnership(t *testing.T) {
	a, out := target("one", INFO)
	b, _ := target("two", DEBUG)
	dup, _ := target("two", INFO)
	l := NewLoggerWithWriters(t.Context(), "first", a)
	other := NewLoggerWithWriters(t.Context(), "second")
	defer l.Close()
	defer other.Close()
	other.AddWriters(b, a)
	if b.claimed.Load() || other.GetLevel() != NONE {
		t.Fatal("partial ownership")
	}
	mustPanic(t, func() { l.ReplaceAllWriters(b, dup) })
	l.Log(0, &Event{Level: INFO}, "retained")
	other.AddWriters(b)
	other.Close()
	l.AddWriters(b)
	if l.GetLevel() != INFO {
		t.Fatal("retired writer attached")
	}
	l.Close()
	l.AddWriters(dup)
	if dup.claimed.Load() || out.String() != "[I] retained\n" {
		t.Fatal(out)
	}
}

type slowSink struct {
	entered, release chan struct{}
	once             sync.Once
	closed           atomic.Int32
}

func (s *slowSink) Write(p []byte) (int, error) {
	s.once.Do(func() { close(s.entered); <-s.release })
	return len(p), nil
}
func (s *slowSink) Close() error { s.closed.Add(1); return nil }

func TestCloseDuringRetirement(t *testing.T) {
	b, _ := target("slow", INFO)
	sink := &slowSink{entered: make(chan struct{}), release: make(chan struct{})}
	b.OutputWriteCloser = sink
	l := NewLoggerWithWriters(t.Context(), "api", b)
	defer l.Close()
	l.Log(0, &Event{Level: INFO}, "before")
	await(t, sink.entered)
	replacement, buf := target("slow", DEBUG)
	swapped := make(chan struct{})
	go func() { defer close(swapped); l.AddWriters(replacement) }()
	until := time.Now().Add(time.Second)
	for l.GetLevel() != DEBUG {
		if time.Now().After(until) {
			t.Fatal("drain holds lock")
		}
		runtime.Gosched()
	}
	l.Log(0, &Event{Level: DEBUG}, "after")
	done := make(chan struct{})
	go func() { defer close(done); l.Close() }()
	await(t, replacement.stopped)
	select {
	case <-done:
		t.Fatal("returned before old worker ended")
	default:
	}
	close(sink.release)
	await(t, swapped)
	await(t, done)
	if sink.closed.Load() != 1 || buf.String() != "[D] after\n" || l.DrainTimeouts() != 0 {
		t.Fatal(buf, sink.closed.Load())
	}
}

func TestRemoveTimeout(t *testing.T) {
	b, _ := target("slow", ERROR)
	sink := &slowSink{entered: make(chan struct{}), release: make(chan struct{})}
	b.OutputWriteCloser = sink
	l := NewLoggerWithWriters(t.Context(), "api", b)
	defer l.Close()
	l.Log(0, &Event{Level: ERROR}, "slow write")
	await(t, sink.entered)
	start := time.Now()
	err := l.RemoveWriter("slow")
	elapsed := time.Since(start)
	close(sink.release)
	await(t, b.stopped)
	if err != nil || l.DrainTimeouts() != 1 || elapsed < 1900*time.Millisecond || elapsed > 3500*time.Millisecond || b.Dropped() != 0 {
		t.Fatal(err, l.DrainTimeouts(), elapsed)
	}
	t.Logf("wait=%v drainTimeouts=%d overflow=%d", elapsed, l.DrainTimeouts(), b.Dropped())
}

func TestParallelUpdates(t *testing.T) {
	const n = 4 * 200
	keep, out := target("keep", INFO)
	l := NewLoggerWithWriters(context.Background(), "app", keep)
	var wg sync.WaitGroup
	begin := make(chan struct{})
	for i := range 4 {
		wg.Go(func() {
			<-begin
			for j := range 200 {
				l.Log(0, &Event{Level: INFO}, "%d/%d", i, j)
			}
		})
	}
	for i := range 2 {
		wg.Go(func() {
			<-begin
			name := fmt.Sprint("tmp", i)
			for j := range 100 {
				w, _ := target(name, ERROR)
				l.AddWriters(w)
				if j%3 == 0 {
					l.ReplaceAllWriters(keep, w)
				}
				if j%2 == 0 {
					_ = l.RemoveWriter(name)
				}
			}
		})
	}
	close(begin)
	wg.Wait()
	l.Close()
	if lines := strings.Count(out.String(), "\n"); lines != n || keep.Dropped() != 0 || l.DrainTimeouts() != 0 {
		t.Fatal(lines, keep.Dropped())
	}
	t.Logf("retained writer received %d lines", n)
}
