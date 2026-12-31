package log

import (
	"fmt"
	"path"
	"strings"
	"time"
)

type Event struct {
	Time time.Time

	Caller   string
	Filename string
	Line     int

	Level Level

	MsgSimpleText string
}

func EventFormatTextMessage(event *Event) []byte {
	timestamp := event.Time.Format("2006/01/02 15:04:05")
	level := strings.ToUpper(event.Level.String()[:1])
	if event.Filename == "" {
		return fmt.Appendf(nil, "%s %s [%s] %s\n", timestamp, event.Caller, level, event.MsgSimpleText)
	}

	caller := path.Base(event.Caller)
	if _, short, found := strings.Cut(caller, "."); found {
		caller = short
	}
	return fmt.Appendf(nil, "%s %s:%d:%s() [%s] %s\n",
		timestamp, path.Base(event.Filename), event.Line, caller, level, event.MsgSimpleText)
}
