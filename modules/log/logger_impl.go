package log

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// projectRoot turns build paths into repository paths. Several packages have a
// profile.go, so the base name alone does not identify the source.
var projectRoot = func() string {
	_, file, _, _ := runtime.Caller(0)
	return strings.TrimSuffix(file, "modules/log/logger_impl.go")
}()

// The zero value is a silent logger. Use a pointer to preserve its identity.
type LoggerImpl struct {
	output atomic.Pointer[writerSet]
}

// Publish the minimum level and the corresponding writers together.
type writerSet struct {
	level   Level
	writers []EventWriter
}

func NewLoggerWithWriters(writers ...EventWriter) *LoggerImpl {
	l := new(LoggerImpl)
	l.ReplaceAllWriters(writers...)
	return l
}

// ReplaceAllWriters changes the destination of subsequent events. It neither
// closes shared writers nor waits for events using the previous set.
func (l *LoggerImpl) ReplaceAllWriters(writers ...EventWriter) {
	if len(writers) == 0 {
		l.output.Store(nil)
		return
	}
	set := &writerSet{level: NONE, writers: slices.Clone(writers)}
	for _, w := range set.writers {
		set.level = min(set.level, w.Mode.Level)
	}
	l.output.Store(set)
}

func (l *LoggerImpl) GetLevel() Level {
	if set := l.output.Load(); set != nil {
		return set.level
	}
	return NONE
}

func (l *LoggerImpl) Trace(format string, v ...any) {
	l.Log(1, Event{Level: TRACE}, format, v...)
}

func (l *LoggerImpl) Debug(format string, v ...any) {
	l.Log(1, Event{Level: DEBUG}, format, v...)
}

func (l *LoggerImpl) Info(format string, v ...any) {
	l.Log(1, Event{Level: INFO}, format, v...)
}

func (l *LoggerImpl) Warn(format string, v ...any) {
	l.Log(1, Event{Level: WARN}, format, v...)
}

func (l *LoggerImpl) Error(format string, v ...any) {
	l.Log(1, Event{Level: ERROR}, format, v...)
}

// Log fills missing metadata on a copy and dispatches through one writer snapshot.
func (l *LoggerImpl) Log(skip int, event Event, format string, v ...any) {
	set := l.output.Load()
	if set == nil || event.Level < set.level {
		return
	}
	if event.Time.IsZero() {
		event.Time = time.Now()
	}
	if event.Caller == "" {
		event.Caller = "unknown"
		if pc, file, line, ok := runtime.Caller(skip + 1); ok {
			event.Filename, event.Line = strings.TrimPrefix(file, projectRoot), line
			if fn := runtime.FuncForPC(pc); fn != nil {
				event.Caller = fn.Name()
			}
		}
	}
	event.MsgSimpleText = fmt.Sprintf(format, withoutColors(v)...)
	set.send(&event, format, v)
}

func (set *writerSet) send(event *Event, format string, args []any) {
	// Writers that agree on colors share one formatted line.
	var plain, colored []byte

	for _, w := range set.writers {
		if event.Level < w.Mode.Level {
			continue
		}
		line := &plain
		if w.Mode.Colorize {
			line = &colored
		}
		if *line == nil {
			*line = EventFormatTextMessage(w.Mode, event, format, args...)
		}
		data := *line

		n, err := w.Output.Write(data)

		if err == nil && n != len(data) {
			err = io.ErrShortWrite
		}

		if err != nil {
			fmt.Fprintf(
				os.Stderr,
				"log writer %q: %v\n",
				w.Name,
				err,
			)
		}
	}
}
