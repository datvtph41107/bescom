// Package log emits Gitea-style text records. Pass only reviewed, non-secret data.
package log

import (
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
var operational atomic.Pointer[LoggerManager]

// StartDefault publishes an application manager with fresh private writers.
// Stop producers before invoking the returned function. Stop restores synchronous
// stderr before draining the old queues. Never bind this worker to a request or
// signal context: cancellation would interrupt the drain. Stop returns false
// if any logger recorded a drain timeout. Avoid reporting a blocked stream back to that stream.
func StartDefault(writers ...EventWriter) func() bool {
	if len(writers) == 0 {
		panic("log: default logger requires a writer")
	}
	m := NewManager()
	live := m.GetLogger(DEFAULT)
	if !live.updateWriters(true, writers) {
		m.Close()
		panic("log: writer already owned")
	}
	if !operational.CompareAndSwap(nil, m) {
		m.Close()
		panic("log: default logger already running")
	}
	return sync.OnceValue(func() bool {
		operational.CompareAndSwap(m, nil)
		return m.Close()
	})
}

// GetLogger resolves a stable name for the current run. Outside a run all
// names share bootstrap. Never configure bootstrap or cache it across startup.
func GetLogger(name string) *LoggerImpl {
	if m := operational.Load(); m != nil {
		if logger := m.GetLogger(name); logger != nil {
			return logger
		}
	}
	return &bootstrapLogger
}

func Log(skip int, level Level, format string, v ...any) {
	GetLogger(DEFAULT).Log(skip+1, &Event{Level: level}, format, v...)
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
