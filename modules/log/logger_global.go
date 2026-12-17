// Package log emits Gitea-style text records. Pass only reviewed, non-secret data.
package log

import (
	"fmt"
	"os"
)

// FallbackErrorf reports internal diagnostics without re-entering a logger.
// Never pass a message, arguments, stack, or raw error from an event here.
func FallbackErrorf(format string, args ...any) {
	_, _ = fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Early diagnostics must be available before the application reads settings.
// No queue, file ownership or global standard-log redirection in this stage.
var defaultLogger = LoggerImpl{
	mode: WriterMode{
		Level:           INFO,
		StacktraceLevel: NONE,
		Colorize:        CanColorStderr,
	},
	out: os.Stderr,
}

func Log(skip int, level Level, format string, v ...any) {
	defaultLogger.Log(skip+1, &Event{Level: level}, format, v...)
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
