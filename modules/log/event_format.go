package log

import (
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"
)

type Event struct {
	Time time.Time

	Caller   string
	Filename string
	Line     int

	Level Level

	MsgSimpleText string // The message without colors.
}

// EventFormatTextMessage makes one line. Colors never change its text.
func EventFormatTextMessage(mode WriterMode, event *Event, msgFormat string, msgArgs ...any) []byte {
	buf := make([]byte, 0, 256)
	add := func(s string, colors ...ColorAttribute) {
		if mode.Colorize {
			buf = appendColor(buf, colors...)
		}
		buf = append(buf, s...)
		if mode.Colorize {
			buf = appendColor(buf, Reset)
		}
		buf = append(buf, ' ')
	}

	add(event.Time.Format("2006/01/02 15:04:05"), FgCyan)
	add(source(event), FgGreen)
	add("["+strings.ToUpper(event.Level.String()[:1])+"]", event.Level.colors()...)

	// Reuse the text when it has no colors, so that every writer shows the same
	// message even if an argument would print differently the second time.
	if mode.Colorize && hasColor(msgArgs) {
		buf = fmt.Appendf(buf, msgFormat, msgArgs...)
	} else {
		buf = append(buf, event.MsgSimpleText...)
	}
	return append(buf, '\n')
}

func source(event *Event) string {
	if event.Filename == "" {
		return event.Caller
	}
	caller := path.Base(event.Caller)
	if _, short, found := strings.Cut(caller, "."); found {
		caller = short
	}
	return event.Filename + ":" + strconv.Itoa(event.Line) + ":" + caller + "()"
}
