// Package log emits Gitea-style text records. Pass only reviewed, non-secret data.
package log

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
)

// FallbackErrorf reports internal diagnostics without re-entering a logger.
// Never pass a message, arguments, stack, or raw error from an event here.
func FallbackErrorf(format string, args ...any) {
	_, _ = fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Early diagnostics must be available before the application reads settings.
// No queue, file ownership or global standard-log redirection in this stage.
var bootstrapLogger = LoggerImpl{
	mode: WriterMode{
		Level:           INFO,
		StacktraceLevel: NONE,
		Colorize:        CanColorStderr,
	},
	out: os.Stderr,
}

// A nil pointer selects synchronous stderr, including before main and after shutdown.
var operational atomic.Pointer[LoggerImpl]

// StartDefault installs a single application-owned logger with fresh private writers.
// Stop producers before invoking the returned function. Stop restores synchronous
// stderr before draining the old queues. Never bind this worker to a request or
// signal context: cancellation would interrupt the drain. Stop returns false
// on a drain timeout. Avoid reporting a blocked stream back to that stream.
func StartDefault(writers ...EventWriter) func() bool {
	if len(writers) == 0 {
		panic("log: default logger requires a writer")
	}
	live := NewLoggerWithWriters(context.Background(), "default", writers...)
	if !operational.CompareAndSwap(nil, live) {
		live.Close()
		panic("log: default logger already running")
	}
	return sync.OnceValue(func() bool {
		operational.Store(nil)
		live.Close()
		return live.DrainTimeouts() == 0
	})
}

func Log(skip int, level Level, format string, v ...any) {
	logger := operational.Load()
	if logger == nil {
		logger = &bootstrapLogger
	}
	logger.Log(skip+1, &Event{Level: level}, format, v...)
}

func Trace(format string, v ...any) {
	Log(1, TRACE, format, v...)
}

func Debug(format string, v ...any) {
	Log(1, DEBUG, format, v...)
}

func Info(format string, v ...any) {
	Log(1, INFO, format, v...)
}

func Warn(format string, v ...any) {
	Log(1, WARN, format, v...)
}

func Error(format string, v ...any) {
	Log(1, ERROR, format, v...)
}

func ErrorWithSkip(skip int, format string, v ...any) {
	Log(skip+1, ERROR, format, v...)
}
