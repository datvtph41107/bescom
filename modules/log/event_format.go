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
	caller := path.Base(event.Caller)

	if _, short, found := strings.Cut(caller, "."); found {
		caller = short
	}
	// []byte -> console và file đều hỗ trợ:Write(p []byte) (n int, err error)
	// thay vì fmt.Printf()	Ghi stdout, fmt.Fprintf()	Ghi io.Writer, fmt.Sprintf()	Trả về string
	return fmt.Appendf(
		nil,
		"%s %s:%d:%s() [%s] %s\n",
		event.Time.Format("2006/01/02 15:04:05"),
		path.Base(event.Filename),
		event.Line,
		caller,
		strings.ToUpper(event.Level.String()[:1]),
		event.MsgSimpleText,
	)
}
