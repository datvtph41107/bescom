package log

import (
	"fmt"
	"io"
	"path"
	"runtime"
	"strings"
	"time"
)

// LoggerImpl uses one synchronous destination during bootstrap.
type LoggerImpl struct {
	mode WriterMode
	out  io.Writer
}

func (l *LoggerImpl) GetLevel() Level { return l.mode.Level }

func (l *LoggerImpl) Log(skip int, event *Event, format string, logArgs ...any) {
	if l.out == nil || event.Level < l.GetLevel() {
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
	plain, colored := prepareArgs(logArgs, l.mode.Colorize)
	event.MsgSimpleText = fmt.Sprintf(format, plain...)
	line := formatText(&l.mode, event, format, colored)
	// A failed stderr write must never be sent back through the same logger.
	_, _ = l.out.Write(line)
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
