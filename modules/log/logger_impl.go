package log

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"time"
)

type LoggerImpl struct {
	level   Level
	writers []EventWriter
}

func NewLoggerWithWriters(writers ...EventWriter) *LoggerImpl {
	l := &LoggerImpl{
		level:   NONE,
		writers: slices.Clone(writers),
	}

	for _, w := range l.writers {
		if w.Mode.Level < l.level {
			l.level = w.Mode.Level
		}
	}

	return l
}

func (l *LoggerImpl) GetLevel() Level {
	return l.level
}

func (l *LoggerImpl) Log(
	skip int,
	level Level,
	format string,
	v ...any,
) {
	if level < l.level {
		return
	}

	event := Event{
		Time:     time.Now(),
		Level:    level,
		Caller:   "unknown",
		Filename: "unknown",
	}

	if pc, file, line, ok := runtime.Caller(skip + 1); ok {
		event.Filename = file
		event.Line = line

		if fn := runtime.FuncForPC(pc); fn != nil {
			event.Caller = fn.Name()
		}
	}

	event.MsgSimpleText = fmt.Sprintf(format, v...)

	l.SendLogEvent(&event)
}

func (l *LoggerImpl) SendLogEvent(event *Event) {
	data := EventFormatTextMessage(event)

	for _, w := range l.writers {
		if event.Level < w.Mode.Level {
			continue
		}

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
