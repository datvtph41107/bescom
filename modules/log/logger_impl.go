// Async dispatch adapted from Gitea modules/log/logger_impl.go. See LICENSE.gitea.
// Copyright 2023 The Gitea Authors
// SPDX-License-Identifier: MIT

package log

import (
	"context"
	"fmt"
	"io"
	"path"
	"runtime"
	"strings"
	"sync"
	"time"
)

// LoggerImpl writes synchronously when out is set (bootstrap). A constructed
// logger owns a fixed set of asynchronous writers. Do not copy after first use.
type LoggerImpl struct {
	mode WriterMode
	out  io.Writer

	name          string
	ctx           context.Context
	cancel        context.CancelFunc
	eventWriters  map[string]EventWriter // immutable after construction
	eventWriterMu sync.RWMutex           // serializes queue closure against sends
	closed        bool
	closeOnce     sync.Once
}

// NewLoggerWithWriters takes exclusive ownership of fresh, configured writers.
// Use an application context. Call Close before cancelling it to drain queues.
// Duplicate names, incomplete writers and attaching a writer twice are
// programming errors. Do not change the writer configuration after this call.
func NewLoggerWithWriters(ctx context.Context, name string, writers ...EventWriter) *LoggerImpl {
	l := &LoggerImpl{
		name:         name,
		mode:         WriterMode{Level: NONE, StacktraceLevel: NONE},
		eventWriters: make(map[string]EventWriter, len(writers)),
	}
	for _, w := range writers {
		b := w.Base()
		if b.Mode == nil || b.Queue == nil || b.FormatMessage == nil || b.OutputWriteCloser == nil {
			panic("log: incomplete writer")
		}
		if _, exists := l.eventWriters[w.GetWriterName()]; exists {
			panic("log: duplicate writer name")
		}
		l.eventWriters[w.GetWriterName()] = w
		l.mode.Level = min(l.mode.Level, w.GetLevel())
		l.mode.StacktraceLevel = min(l.mode.StacktraceLevel, b.Mode.StacktraceLevel)
		l.mode.Colorize = l.mode.Colorize || b.Mode.Colorize
	}
	for _, w := range l.eventWriters {
		if !w.Base().claimed.CompareAndSwap(false, true) {
			panic("log: writer already owned")
		}
	}
	l.ctx, l.cancel = context.WithCancel(ctx)
	for _, w := range l.eventWriters {
		b := w.Base()
		b.stopped = make(chan struct{})
		go func() {
			defer close(b.stopped)
			w.Run(l.ctx)
		}()
	}
	return l
}

func (l *LoggerImpl) GetLevel() Level { return l.mode.Level }

func (l *LoggerImpl) accepts(event *Event) bool {
	if event == nil || (l.ctx != nil && l.ctx.Err() != nil) {
		return false
	}
	if l.out == nil && len(l.eventWriters) == 0 {
		FallbackErrorf("log: logger %q has no writers", l.name)
		return false
	}
	return event.Level >= l.GetLevel()
}

// Log fills in the caller's event and formats arguments synchronously.
// Each in-flight call needs its own event. Reuse is safe after return.
func (l *LoggerImpl) Log(skip int, event *Event, format string, logArgs ...any) {
	if !l.accepts(event) {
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
	if threshold := l.mode.StacktraceLevel; threshold != NONE && threshold != UNDEFINED && event.Level >= threshold && event.Stacktrace == "" {
		event.Stacktrace = Stack(skip + 1)
	}
	plain, colored := prepareArgs(logArgs, l.mode.Colorize)
	event.MsgSimpleText = fmt.Sprintf(format, plain...)
	if l.out == nil {
		// Only the producer sees the format arguments. Keep the caller's
		// Event free of references to the argument slice after dispatch.
		prepared := *event
		prepared.msgFormat, prepared.msgArgs = format, plain
		if colored != nil {
			prepared.msgArgs = colored
		}
		l.SendLogEvent(&prepared)
		return
	}
	line := formatText(&l.mode, event, format, colored)
	// A failed stderr write must never be sent back through the same logger.
	_, _ = l.out.Write(line)
}

// SendLogEvent dispatches a prepared event. Formatters run on the producer
// and must treat the event as read-only and return an independent buffer.
func (l *LoggerImpl) SendLogEvent(event *Event) {
	if !l.accepts(event) {
		return
	}
	// The caller may reuse event after return. All queued messages share
	// this snapshot, never the caller's arguments or mutable event pointer.
	origin := *event
	origin.msgFormat, origin.msgArgs = "", nil
	for _, w := range l.eventWriters {
		if origin.Level < w.GetLevel() {
			continue
		}
		b := w.Base()
		msg := b.FormatMessage(b.Mode, &origin, event.msgFormat, event.msgArgs...)
		formatted := &EventFormatted{Origin: &origin, Msg: msg}

		// Never call a formatter, a Stringer or an output under this lock.
		l.eventWriterMu.RLock()
		if l.closed || l.ctx.Err() != nil {
			l.eventWriterMu.RUnlock()
			return
		}
		select {
		case b.Queue <- formatted:
		default:
			b.dropped.Add(1)
		}
		l.eventWriterMu.RUnlock()
	}
}

// Close rejects further sends and gives all writers a single drain budget.
// Cancellation cannot interrupt a blocked OS write.
func (l *LoggerImpl) Close() {
	if l.cancel == nil {
		return
	}
	l.closeOnce.Do(func() {
		defer l.cancel()
		l.eventWriterMu.Lock()
		l.closed = true
		for _, w := range l.eventWriters {
			close(w.Base().Queue)
		}
		l.eventWriterMu.Unlock()

		timer := time.NewTimer(2 * time.Second)
		defer timer.Stop()
		for _, w := range l.eventWriters {
			select {
			case <-w.Base().stopped:
			case <-timer.C:
				return
			}
		}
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
