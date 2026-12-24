package log

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

// These tests own the process default for their duration. Do not run in parallel.
func TestDefaultHandoff(t *testing.T) {
	var early bytes.Buffer
	original := bootstrapLogger.out
	bootstrapLogger.out = &early
	defer func() { bootstrapLogger.out = original }()

	Error("config failed")
	if !strings.Contains(early.String(), "config failed") {
		t.Fatal("bootstrap did not write synchronously")
	}
	w, out := target("console", INFO)
	stop := StartDefault(w)
	defer stop()
	Debug("filtered")
	Info("ready")
	Error("failure %d", 42)
	stop()
	if got := out.String(); got != "[I] ready\n[E] failure 42\n" {
		t.Fatalf("unexpected drain %q", got)
	}
	Error("after stop")
	if !strings.Contains(early.String(), "after stop") || strings.Contains(early.String(), "ready") {
		t.Fatalf("bootstrap output %q", early.String())
	}

	next, second := target("console", INFO)
	finish := StartDefault(next)
	defer finish()
	stop() // A stale cleanup must not remove the next logger.
	Info("again")
	finish()
	if second.String() != "[I] again\n" {
		t.Fatal(second)
	}
}

func TestDefaultRejectsDuplicate(t *testing.T) {
	mustPanic(t, func() { StartDefault() })
	w, out := target("active", INFO)
	stop := StartDefault(w)
	defer stop()
	other, _ := target("other", INFO)
	mustPanic(t, func() { StartDefault(other) })
	await(t, other.stopped)
	Info("retained")
	stop()
	if out.String() != "[I] retained\n" {
		t.Fatal(out)
	}
}

func TestDefaultConcurrentDrain(t *testing.T) {
	w, out := target("console", INFO)
	stop := StartDefault(w)
	defer stop()
	var producers sync.WaitGroup
	for range 4 {
		producers.Go(func() {
			for range 100 {
				Info("record")
			}
		})
	}
	producers.Wait()
	var stops sync.WaitGroup
	for range 4 {
		stops.Go(func() {
			if !stop() {
				t.Error("unexpected timeout")
			}
		})
	}
	stops.Wait()
	if strings.Count(out.String(), "[I] record\n") != 400 || w.Dropped() != 0 || operational.Load() != nil {
		t.Fatal("incomplete drain or default still active")
	}
}

func TestDefaultDrainTimeout(t *testing.T) {
	w, _ := target("slow", INFO)
	sink := &slowSink{entered: make(chan struct{}), release: make(chan struct{})}
	w.OutputWriteCloser = sink
	stop := StartDefault(w)
	defer stop()
	defer func() { close(sink.release); await(t, w.stopped) }()
	Info("blocked")
	await(t, sink.entered)
	if stop() || stop() || operational.Load() != nil {
		t.Fatal("timeout must restore bootstrap and remain observable")
	}
}
