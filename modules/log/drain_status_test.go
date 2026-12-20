package log

import (
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type stalledWrite struct {
	*slowSink
	fail bool
}

func (s *stalledWrite) Write(p []byte) (int, error) {
	_, _ = s.slowSink.Write(p)
	if s.fail {
		return 1, io.ErrShortWrite
	}
	return len(p), nil
}

func TestDrainStatusInFlight(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{
		{"late success", false},
		{"late partial failure", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := NewEventWriterBase("db", "memory", WriterMode{Level: DEBUG, PrioritizeErrors: true})
				sink := &stalledWrite{slowSink: &slowSink{entered: make(chan struct{}), release: make(chan struct{})}, fail: tc.fail}
				w.OutputWriteCloser = sink
				w.usesStderr = true
				l := NewLoggerWithWriters(t.Context(), "db", w)
				l.Log(0, &Event{Level: ERROR}, "blocked")
				<-sink.entered
				l.Log(0, &Event{Level: DEBUG}, "waiting")
				start := time.Now()
				l.Close()
				l.Close()
				want := DrainStatus{Pending: 1, InFlight: ERROR}
				if got := w.DrainStatus(); got != want || time.Since(start) != 2*time.Second || l.DrainTimeouts() != 1 || w.WriteFailures() != 0 {
					t.Fatalf("timeout: %+v", got)
				}
				close(sink.release)
				<-w.stopped
				want.InFlight, want.Stopped = UNDEFINED, true
				var failures uint64
				if tc.fail {
					failures = 1
				}
				if got := w.DrainStatus(); got != want || w.WriteFailures() != failures || w.Dropped() != 0 {
					t.Fatalf("after late write: %+v, failures=%d", got, w.WriteFailures())
				}
			})
		})
	}
}

func TestDrainStatusRetiredWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := NewEventWriterBase("slow", "memory", WriterMode{Level: DEBUG, Expression: "visible"})
		sink := &gatedOutput{slowSink: &slowSink{entered: make(chan struct{}), release: make(chan struct{})}}
		w.OutputWriteCloser = sink
		l := NewLoggerWithWriters(t.Context(), "app", w)
		defer l.Close()
		l.Log(0, &Event{Level: ERROR}, "filtered")
		l.Log(0, &Event{Level: INFO}, "visible")
		<-sink.entered
		l.Log(0, &Event{Level: ERROR}, "visible again")
		if err := l.RemoveWriter("slow"); err != nil {
			t.Fatal(err)
		}
		want := DrainStatus{Pending: 1, PendingErrors: 1, InFlight: INFO}
		if got := w.DrainStatus(); got != want || l.DrainTimeouts() != 1 {
			t.Fatalf("retirement: %+v", got)
		}
		// Removal times out without cancelling the owning logger.
		close(sink.release)
		<-w.stopped
		if got := w.DrainStatus(); got != (DrainStatus{Stopped: true}) || !strings.Contains(sink.buf.String(), "visible again") {
			t.Fatalf("late drain: %+v", got)
		}
	})
}

// A timeout can also occur after every event has been written.
type stalledClose struct {
	*slowSink
}

func (s *stalledClose) Write(p []byte) (int, error) { return len(p), nil }

func (s *stalledClose) Close() error {
	close(s.entered)
	<-s.release
	return nil
}

func TestDrainStatusBlockedClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, _ := target("db", DEBUG)
		sink := &stalledClose{&slowSink{entered: make(chan struct{}), release: make(chan struct{})}}
		w.OutputWriteCloser = sink
		l := NewLoggerWithWriters(t.Context(), "db", w)
		l.Log(0, &Event{Level: ERROR}, "written")
		l.Close()
		<-sink.entered
		if got := w.DrainStatus(); got != (DrainStatus{}) || l.DrainTimeouts() != 1 {
			t.Fatalf("no events should be left: %+v", got)
		}
		close(sink.release)
		<-w.stopped
		if got := w.DrainStatus(); got != (DrainStatus{Stopped: true}) {
			t.Fatalf("after close: %+v", got)
		}
	})
}
