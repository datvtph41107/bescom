package log

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type firstWriteFails struct {
	n          int
	err        error
	attempts   int
	successful []string
}

func (s *firstWriteFails) Write(p []byte) (int, error) {
	s.attempts++
	if s.attempts == 1 {
		return s.n, s.err
	}
	s.successful = append(s.successful, string(p))
	return len(p), nil
}
func (*firstWriteFails) Close() error { return nil }

// Own stderr for the duration of the test. Do not run in parallel.
func TestFailedEventIsNotReplayed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		n      int
		err    error
		stderr bool
	}{
		{"write error", 0, errors.New("private-error"), false},
		{"partial error", 2, io.ErrShortWrite, false},
		{"silent short write", 2, nil, false},
		{"stderr failure", 0, errors.New("private-error"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := os.CreateTemp(t.TempDir(), "fallback")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			saved := os.Stderr
			os.Stderr = f
			defer func() { os.Stderr = saved }()
			w := NewEventWriterConsole("test", WriterMode{
				Level: INFO, Flags: FlagsFromBits(Llevelinitial),
				WriterOption: WriterConsoleOption{Stderr: tc.stderr},
			})
			dst := &firstWriteFails{n: tc.n, err: tc.err}
			b := w.Base()
			b.OutputWriteCloser = dst
			l := NewLoggerWithWriters(t.Context(), "test", w)
			l.Log(0, &Event{Level: INFO}, "private-message")
			l.Log(0, &Event{Level: INFO}, "next")
			l.Close()
			await(t, b.stopped)
			if b.WriteFailures() != 1 || b.Dropped() != 0 || l.DrainTimeouts() != 0 {
				t.Fatalf("failures=%d overflow=%d timeouts=%d", b.WriteFailures(), b.Dropped(), l.DrainTimeouts())
			}
			if dst.attempts != 2 || len(dst.successful) != 1 || dst.successful[0] != "[I] next\n" {
				t.Fatal("unexpected retry or next event lost")
			}
			data, err := os.ReadFile(f.Name())
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), "private-") || (len(data) == 0) != tc.stderr {
				t.Fatalf("unexpected fallback %q", data)
			}
		})
	}
}

func TestShortWritesAcrossFormats(t *testing.T) {
	b, _ := target("formats", INFO)
	b.usesStderr = true
	b.OutputWriteCloser = shortSink{}
	for _, m := range []any{[]byte("message"), "message", strings.NewReader("message"), 12345} {
		b.Queue <- &EventFormatted{Origin: &Event{}, Msg: m}
	}
	close(b.Queue)
	b.Run(t.Context())
	if got := b.WriteFailures(); got != 4 {
		t.Fatalf("got %d failures", got)
	}
}

type shortSink struct{}

func (shortSink) Write(p []byte) (int, error) { return len(p) / 2, nil }
func (shortSink) Close() error                { return nil }
