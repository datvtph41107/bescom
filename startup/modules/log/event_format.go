// Text layout follows Gitea modules/log/event_format.go. See LICENSE.gitea.
package log

import (
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"
)

type Event struct {
	Time          time.Time
	Caller        string
	Filename      string
	Line          int
	Level         Level
	MsgSimpleText string
	Stacktrace    string

	// Producer-only fields, cleared on the snapshot passed to workers.
	msgFormat string
	msgArgs   []any
}

// EventFormatted belongs to one writer. Treat Origin as read-only after dispatch.
// The producer must not reuse a message buffer while the writer can read it.
type EventFormatted struct {
	Origin *Event
	Msg    any
}

type EventFormatter func(
	mode *WriterMode,
	event *Event,
	msgFormat string,
	msgArgs ...any,
) []byte

// EventFormatTextMessage never modifies the input event.
func EventFormatTextMessage(mode *WriterMode, event *Event, msgFormat string, msgArgs ...any) []byte {
	// LoggerImpl already prepared the plain text. A mixed writer set may
	// still pass color arguments, which a plain writer need not inspect.
	if !mode.Colorize && event.MsgSimpleText != "" {
		return formatText(mode, event, "", nil)
	}
	plain, colored := prepareArgs(msgArgs, mode.Colorize)

	value := *event
	if value.MsgSimpleText == "" && msgFormat != "" {
		value.MsgSimpleText = fmt.Sprintf(msgFormat, plain...)
	}

	return formatText(mode, &value, msgFormat, colored)
}

func formatText(mode *WriterMode, event *Event, format string, colored []any) []byte {
	flags := mode.Flags.Bits()

	buf := make([]byte, 0, len(mode.Prefix)+len(event.MsgSimpleText)+len(event.Filename)+len(event.Caller)+64)
	buf = append(buf, mode.Prefix...)
	if flags&(Ldate|Ltime|Lmicroseconds) != 0 {
		if mode.Colorize {
			buf = append(buf, fgCyanBytes...)
		}
		buf = appendTimestamp(buf, event.Time, flags)
		if mode.Colorize {
			buf = append(buf, resetBytes...)
		}
	}

	buf = appendSource(buf, event, flags, mode.Colorize)
	if flags&(Llevel|Llevelinitial) != 0 {
		label := strings.ToUpper(event.Level.String())

		if flags&Llevelinitial != 0 {
			label = label[:1]
		}

		if mode.Colorize {
			buf = append(buf, levelColors[event.Level]...)
		}

		buf = append(buf, '[')
		buf = append(buf, label...)
		buf = append(buf, ']')
		if mode.Colorize {
			buf = append(buf, resetBytes...)
		}

		buf = append(buf, ' ')
	}

	if flags&Lgopid != 0 {
		buf = append(buf, "[no-gopid] "...)
	}
	msg := event.MsgSimpleText

	if colored != nil {
		msg = fmt.Sprintf(format, colored...)
	}
	buf = append(buf, strings.TrimSuffix(msg, "\n")...)

	if event.Stacktrace != "" && mode.StacktraceLevel != UNDEFINED && mode.StacktraceLevel <= event.Level {
		for line := range strings.SplitSeq(event.Stacktrace, "\n") {
			buf = append(buf, '\n', '\t')
			buf = append(buf, line...)
		}
		buf = append(buf, '\n')
	}

	return append(buf, '\n')
}

func appendSource(buf []byte, event *Event, flags uint32, colorize bool) []byte {
	file, caller := event.Filename, event.Caller
	switch flags & Lmedfile {
	case Lmedfile:
		// Keep the last 20 bytes, extending left to a directory boundary.
		const limit = 20
		if len(file) > limit {
			if cut := strings.LastIndexByte(file[:len(file)-limit], '/'); cut >= 0 {
				file = ".../" + file[cut+1:]
			}
		}
	case Lshortfile:
		if file != "" {
			file = path.Base(file)
		}
	case 0:
		file = ""
	}

	if flags&(Lfuncname|Lshortfuncname) == 0 {
		caller = ""
	} else if flags&Lshortfuncname != 0 {
		base := caller[strings.LastIndexByte(caller, '/')+1:]
		if _, name, ok := strings.Cut(base, "."); ok {
			caller = strings.ReplaceAll(name, ".func", ".")
		}
	}

	if file == "" && caller == "" {
		return buf
	}
	if colorize {
		buf = append(buf, fgGreenBytes...)
	}
	if file != "" {
		buf = append(buf, file...)
		buf = append(buf, ':')
		buf = strconv.AppendInt(buf, int64(event.Line), 10)
		if caller != "" {
			buf = append(buf, ':')
		}
	}
	buf = append(buf, caller...)
	if colorize {
		buf = append(buf, resetBytes...)
	}
	return append(buf, ' ')
}

// appendPair is only for calendar and clock components in the range 0..99.
func appendPair(b []byte, n int) []byte {
	return append(b, '0'+byte(n/10), '0'+byte(n%10))
}
func appendTimestamp(b []byte, t time.Time, flags uint32) []byte {
	if flags&LUTC != 0 {
		t = t.UTC()
	}
	if flags&Ldate != 0 {
		y, m, d := t.Date()
		if y >= 0 && y <= 9999 {
			b = appendPair(b, y/100)
			b = appendPair(b, y%100)
		} else {
			b = t.AppendFormat(b, "2006")
		}
		b = appendPair(append(b, '/'), int(m))
		b = appendPair(append(b, '/'), d)
		b = append(b, ' ')
	}
	if flags&(Ltime|Lmicroseconds) != 0 {
		h, m, s := t.Clock()
		b = appendPair(b, h)
		b = appendPair(append(b, ':'), m)
		b = appendPair(append(b, ':'), s)
		if flags&Lmicroseconds != 0 {
			us := t.Nanosecond() / 1000
			b = appendPair(append(b, '.'), us/10000)
			b = appendPair(b, us/100%100)
			b = appendPair(b, us%100)
		}
		b = append(b, ' ')
	}
	return b
}
