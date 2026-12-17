// Async dispatch adapted from Gitea modules/log/logger_impl.go. See LICENSE.gitea.
// Copyright 2023 The Gitea Authors
// SPDX-License-Identifier: MIT

package log

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// writerEntry freezes the routing information before a writer is published.
// Never modify the underlying writer's configuration after attaching it.
type writerEntry struct {
	writer EventWriter
	base   *EventWriterBaseImpl
	level  Level
}

// LoggerImpl keeps bootstrap output synchronous. Async loggers publish a new
// writer map on each configuration change. Never mutate a published map.
type LoggerImpl struct {
	mode WriterMode
	out  io.Writer

	name          string
	ctx           context.Context
	cancel        context.CancelFunc
	eventWriterMu sync.RWMutex
	eventWriters  map[string]writerEntry
	running       map[chan struct{}]struct{} // includes detached workers still draining
	closed        bool
	closeOnce     sync.Once
	drainTimeouts atomic.Uint64
}

// NewLoggerWithWriters starts private writers on an application context.
// Stop producers and call Close before cancelling the context for a graceful drain.
func NewLoggerWithWriters(ctx context.Context, name string, writers ...EventWriter) *LoggerImpl {
	l := &LoggerImpl{
		name:    name,
		running: make(map[chan struct{}]struct{}),
		mode:    WriterMode{Level: NONE, StacktraceLevel: NONE},
	}
	l.ctx, l.cancel = context.WithCancel(ctx)
	if !l.updateWriters(true, writers) {
		l.cancel()
		panic("log: writer already owned")
	}
	return l
}

// AddWriters replaces matching names and keeps all other writers.
func (l *LoggerImpl) AddWriters(writers ...EventWriter) {
	if len(writers) > 0 && !l.updateWriters(false, writers) {
		FallbackErrorf("log: AddWriters rejected an owned or retired writer")
	}
}

// ReplaceAllWriters publishes the entire set at once. An empty set detaches all.
func (l *LoggerImpl) ReplaceAllWriters(writers ...EventWriter) {
	if !l.updateWriters(true, writers) {
		FallbackErrorf("log: ReplaceAllWriters rejected an owned or retired writer")
	}
}

// A private writer belongs to one logger for life. An ownership conflict
// rejects the batch. Duplicate names and malformed writers are caller bugs.
func (l *LoggerImpl) updateWriters(replace bool, writers []EventWriter) bool {
	incoming := make(map[string]writerEntry, len(writers))
	for _, w := range writers {
		name, b := w.GetWriterName(), w.Base()
		if b == nil || b.Mode == nil || b.Queue == nil || b.FormatMessage == nil || b.OutputWriteCloser == nil {
			panic("log: incomplete writer")
		}
		if _, exists := incoming[name]; exists {
			panic("log: duplicate writer name")
		}
		incoming[name] = writerEntry{writer: w, base: b, level: w.GetLevel()}
	}
	wait, ok := l.installWriters(replace, incoming)
	l.waitForWriters(wait)
	return ok
}

// installWriters serializes configuration changes and queue closure. It never
// waits for I/O, calls a formatter or invokes user-defined methods under lock.
func (l *LoggerImpl) installWriters(replace bool, incoming map[string]writerEntry) ([]chan struct{}, bool) {
	l.eventWriterMu.Lock()
	defer l.eventWriterMu.Unlock()
	if l.closed || l.ctx == nil || l.ctx.Err() != nil {
		return nil, true
	}

	next := incoming
	if !replace && len(l.eventWriters) > 0 {
		next = maps.Clone(l.eventWriters)
		maps.Copy(next, incoming)
	}

	// Claim the whole batch before changing live state. Retaining the same
	// instance under the same name must not start a second goroutine.
	var start []writerEntry
	for name, entry := range incoming {
		if l.eventWriters[name].base == entry.base {
			continue
		}
		if !entry.base.claimed.CompareAndSwap(false, true) {
			for _, reserved := range start {
				reserved.base.claimed.Store(false)
			}
			return nil, false
		}
		start = append(start, entry)
	}

	var wait []chan struct{}
	for name, old := range l.eventWriters {
		if next[name].base != old.base {
			close(old.base.Queue)
			wait = append(wait, old.base.stopped)
		}
	}
	for _, entry := range start {
		done := make(chan struct{})
		entry.base.stopped = done
		l.running[done] = struct{}{}
		go func() {
			defer func() {
				l.eventWriterMu.Lock()
				delete(l.running, done)
				close(done)
				l.eventWriterMu.Unlock()
			}()
			entry.writer.Run(l.ctx)
		}()
	}
	l.eventWriters = next
	l.syncLevelInternal()
	return wait, true
}

// RemoveWriter detaches the named writer before waiting for its queued events.
func (l *LoggerImpl) RemoveWriter(name string) error {
	l.eventWriterMu.Lock()
	old, ok := l.eventWriters[name]
	if !ok {
		l.eventWriterMu.Unlock()
		return fs.ErrNotExist
	}
	next := maps.Clone(l.eventWriters)
	delete(next, name)
	l.eventWriters = next
	l.syncLevelInternal()
	close(old.base.Queue)
	l.eventWriterMu.Unlock()
	l.waitForWriters([]chan struct{}{old.base.stopped})
	return nil
}

// Caller holds the write lock. Stack capture and admission have distinct thresholds.
func (l *LoggerImpl) syncLevelInternal() {
	l.mode = WriterMode{Level: NONE, StacktraceLevel: NONE}
	for _, entry := range l.eventWriters {
		m := entry.base.Mode
		l.mode.Level = min(l.mode.Level, entry.level)
		l.mode.StacktraceLevel = min(l.mode.StacktraceLevel, m.StacktraceLevel)
		l.mode.Colorize = l.mode.Colorize || m.Colorize
	}
}

func (l *LoggerImpl) GetLevel() Level {
	l.eventWriterMu.RLock()
	defer l.eventWriterMu.RUnlock()
	return l.mode.Level
}

// Read the routing table and its aggregate settings in one generation.
func (l *LoggerImpl) snapshot(event *Event) (WriterMode, map[string]writerEntry, bool) {
	if event == nil {
		return WriterMode{}, nil, false
	}
	if l.out != nil {
		return l.mode, nil, event.Level >= l.mode.Level
	}
	l.eventWriterMu.RLock()
	mode, writers, closed := l.mode, l.eventWriters, l.closed
	l.eventWriterMu.RUnlock()
	if closed || (l.ctx != nil && l.ctx.Err() != nil) {
		return WriterMode{}, nil, false
	}
	if len(writers) == 0 {
		FallbackErrorf("log: logger %q has no writers", l.name)
		return WriterMode{}, nil, false
	}
	return mode, writers, event.Level >= mode.Level
}

// Log fills in the caller's event and formats arguments synchronously.
// Each in-flight call needs its own event. Reuse is safe after return.
func (l *LoggerImpl) Log(skip int, event *Event, format string, logArgs ...any) {
	mode, writers, ok := l.snapshot(event)
	if !ok {
		return
	}
	if event.Time.IsZero() {
		event.Time = time.Now()
	}
	if event.Caller == "" {
		if pc, file, line, ok := runtime.Caller(skip + 1); ok {
			if fn := runtime.FuncForPC(pc); fn != nil {
				event.Caller = strings.ReplaceAll(fn.Name(), "[...]", "") + "()"
			}
			event.Filename, event.Line = sourceFile(file), line
		}
	}
	if threshold := mode.StacktraceLevel; threshold != NONE && threshold != UNDEFINED && event.Level >= threshold && event.Stacktrace == "" {
		event.Stacktrace = Stack(skip + 1)
	}
	plain, colored := prepareArgs(logArgs, mode.Colorize)
	event.MsgSimpleText = fmt.Sprintf(format, plain...)
	if l.out == nil {
		// Only the producer sees the format arguments. Keep the caller's
		// Event free of references to the argument slice after dispatch.
		prepared := *event
		prepared.msgFormat, prepared.msgArgs = format, plain
		if colored != nil {
			prepared.msgArgs = colored
		}
		l.sendLogEvent(&prepared, writers)
		return
	}
	line := formatText(&mode, event, format, colored)
	// A failed stderr write must never be sent back through the same logger.
	_, _ = l.out.Write(line)
}

// SendLogEvent dispatches a prepared event. Formatters run on the producer
// and must treat the event as read-only and return an independent buffer.
func (l *LoggerImpl) SendLogEvent(event *Event) {
	_, writers, ok := l.snapshot(event)
	if ok {
		l.sendLogEvent(event, writers)
	}
}

func (l *LoggerImpl) sendLogEvent(event *Event, writers map[string]writerEntry) {
	// The caller may reuse event after return. All queued messages share
	// this snapshot, never the caller's arguments or mutable event pointer.
	origin := *event
	origin.msgFormat, origin.msgArgs = "", nil
	for name, entry := range writers {
		if origin.Level < entry.level {
			continue
		}
		b := entry.base
		msg := b.FormatMessage(b.Mode, &origin, event.msgFormat, event.msgArgs...)
		formatted := &EventFormatted{Origin: &origin, Msg: msg}

		// Never call a formatter, a Stringer or an output under this lock.
		l.eventWriterMu.RLock()
		// A same-name replacement may have retired b while formatting.
		if l.eventWriters[name].base != b || l.ctx.Err() != nil {
			l.eventWriterMu.RUnlock()
			continue
		}
		select {
		case b.Queue <- formatted:
		default:
			b.dropped.Add(1)
		}
		l.eventWriterMu.RUnlock()
	}
}

// DrainTimeouts counts operations whose shared two-second drain budget expired.
// A timeout does not imply that a blocked Write has returned.
func (l *LoggerImpl) DrainTimeouts() uint64 { return l.drainTimeouts.Load() }

func (l *LoggerImpl) waitForWriters(wait []chan struct{}) {
	if len(wait) == 0 {
		return
	}
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for _, done := range wait {
		select {
		case <-done:
		case <-timer.C:
			l.drainTimeouts.Add(1)
			return
		}
	}
}

// Close also waits for writers detached by concurrent configuration changes.
func (l *LoggerImpl) Close() {
	if l.cancel == nil {
		return
	}
	l.closeOnce.Do(func() {
		defer l.cancel()
		l.eventWriterMu.Lock()
		l.closed = true
		for _, entry := range l.eventWriters {
			close(entry.base.Queue)
		}
		l.eventWriters = nil
		l.syncLevelInternal()
		wait := make([]chan struct{}, 0, len(l.running))
		for done := range l.running {
			wait = append(wait, done)
		}
		l.eventWriterMu.Unlock()
		l.waitForWriters(wait)
	})
}

func sourceFile(file string) string {
	if file == "" {
		return ""
	}
	if projectPackagePrefix != "" {
		if relative, ok := strings.CutPrefix(file, projectPackagePrefix); ok {
			return relative
		}
	}
	// External callers and unknown build layouts must not expose absolute paths.
	return path.Base(file)
}
