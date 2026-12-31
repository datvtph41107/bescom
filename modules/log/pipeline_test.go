package log

import (
	"bytes"
	"strings"
	"testing"
)

type stringProbe func() string

func (p stringProbe) String() string { return p() }

func TestEventUsesOneWriterSnapshot(t *testing.T) {
	var a, b, c bytes.Buffer
	writer := func(buf *bytes.Buffer, lv Level) EventWriter {
		return EventWriter{Mode: WriterMode{Level: lv}, Output: buf}
	}
	l := NewLoggerWithWriters(writer(&a, INFO), writer(&b, DEBUG))
	calls := 0
	msg := stringProbe(func() string { calls++; return "request" })
	for _, lv := range []Level{TRACE, DEBUG, INFO} {
		e := Event{Level: lv, Caller: "HTTPRequest"}
		l.Log(0, e, "%s", msg)
		if !e.Time.IsZero() || e.MsgSimpleText != "" {
			t.Fatal("event mutated")
		}
	}
	if calls != 2 || strings.Count(a.String(), "request") != 1 || strings.Count(b.String(), "request") != 2 || !strings.HasSuffix(b.String(), a.String()) {
		t.Fatal(a.String(), b.String(), calls)
	}
	l.Info("%s", stringProbe(func() string { l.ReplaceAllWriters(writer(&c, INFO)); return "during" }))
	l.Info("after")
	if !strings.Contains(a.String(), "during") || !strings.Contains(b.String(), "during") || strings.Contains(c.String(), "during") || !strings.Contains(c.String(), "after") {
		t.Fatal("writer set changed during dispatch")
	}
}
