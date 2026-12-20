package log

import (
	"bytes"
	"os"
	"strings"
	"sync"
	"testing"
)

type gatedOutput struct {
	*slowSink
	buf bytes.Buffer
}

func (s *gatedOutput) Write(p []byte) (int, error) {
	_, _ = s.slowSink.Write(p)
	return s.buf.Write(p)
}

// Own stderr while checking that the worker never replays a rejected payload.
func TestQueueOverflowFIFO(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "fallback")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	saved := os.Stderr
	os.Stderr = f
	defer func() { os.Stderr = saved }()

	w := NewEventWriterBase("slow", "memory", WriterMode{Level: DEBUG, BufferLen: 20, Flags: FlagsFromBits(Llevelinitial)})
	dst := &gatedOutput{slowSink: &slowSink{entered: make(chan struct{}), release: make(chan struct{})}}
	w.OutputWriteCloser = dst
	healthy, out := target("healthy", DEBUG)
	l := NewLoggerWithWriters(t.Context(), "app", w, healthy)
	defer l.Close()
	unblock := sync.OnceFunc(func() { close(dst.release) })
	defer unblock()
	l.Log(0, &Event{Level: DEBUG}, "first")
	await(t, dst.entered)
	sent := make(chan struct{})
	go func() {
		defer close(sent)
		for range 20 {
			l.Log(0, &Event{Level: DEBUG}, "queued")
		}
		l.Log(0, &Event{Level: WARN}, "over budget")
		l.SendLogEvent(&Event{Level: ERROR, MsgSimpleText: "keep"})
		l.Log(0, &Event{Level: FATAL}, "last")
		l.Log(0, &Event{Level: ERROR}, "private-marker")
	}()
	await(t, sent)
	if len(w.Queue) != 22 || w.Dropped() != 2 || w.DroppedErrors() != 1 {
		t.Fatalf("pending=%d lost=%d errors=%d", len(w.Queue), w.Dropped(), w.DroppedErrors())
	}
	unblock()
	if err := l.RemoveWriter("slow"); err != nil {
		t.Fatal(err)
	}
	l.Close()
	await(t, w.stopped)
	want := "[D] first\n" + strings.Repeat("[D] queued\n", 20) + "[E] keep\n[F] last\n"
	if dst.buf.String() != want || w.WriteFailures() != 0 || l.DrainTimeouts() != 0 {
		t.Fatal("unexpected FIFO delivery or drain failure")
	}
	if healthy.Dropped() != 0 || strings.Count(out.String(), "\n") != 25 || !strings.Contains(out.String(), "private-marker") {
		t.Fatal("one overloaded writer affected another")
	}
	report, err := os.ReadFile(f.Name())
	if err != nil || !bytes.Contains(report, []byte("dropped 2 events, error_or_higher=1")) || bytes.Contains(report, []byte("private-marker")) {
		t.Fatal("unexpected fallback")
	}
}

func TestQueueOverflowConcurrent(t *testing.T) {
	w := NewEventWriterBase("slow", "memory", WriterMode{Level: DEBUG})
	dst := &gatedOutput{slowSink: &slowSink{entered: make(chan struct{}), release: make(chan struct{})}}
	w.OutputWriteCloser = dst
	l := NewLoggerWithWriters(t.Context(), "db", w)
	defer l.Close()
	unblock := sync.OnceFunc(func() { close(dst.release) })
	defer unblock()
	l.Log(0, &Event{Level: DEBUG}, "first")
	await(t, dst.entered)
	send := func(level Level, n int) {
		var wg sync.WaitGroup
		start := make(chan struct{})
		for range 20 {
			wg.Go(func() {
				<-start
				for range n {
					l.Log(0, &Event{Level: level}, "level=%s", level)
				}
			})
		}
		close(start)
		wg.Wait()
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		send(DEBUG, 70)
		send(ERROR, 6)
	}()
	await(t, done)
	unblock()
	l.Close()
	await(t, w.stopped)
	if w.Dropped() != 420 || w.DroppedErrors() != 20 || strings.Count(dst.buf.String(), "level=debug") != 1000 || strings.Count(dst.buf.String(), "level=error") != 100 {
		t.Fatalf("unexpected admission, lost=%d errors=%d", w.Dropped(), w.DroppedErrors())
	}
}
