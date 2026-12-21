package log

import (
	"bytes"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/util"
)

type countedLogValue struct{ calls int }

func (v *countedLogValue) LogString() string {
	v.calls++
	return "safe"
}

func TestPlainWriterReusesPreparedMessage(t *testing.T) {
	mode := &WriterMode{Flags: FlagsFromBits(0)}
	arg := new(countedLogValue)
	event := &Event{Level: INFO, MsgSimpleText: "prepared"}
	got := EventFormatTextMessage(mode, event, "%v", NewColoredValue(arg, FgBlue))
	if string(got) != "prepared\n" || arg.calls != 0 {
		t.Fatalf("got %q, LogString called %d times", got, arg.calls)
	}
	event.MsgSimpleText = ""
	got = EventFormatTextMessage(mode, event, "%v", NewColoredValue(arg, FgBlue))
	if string(got) != "safe\n" || arg.calls != 1 || event.MsgSimpleText != "" {
		t.Fatalf("fallback got %q, LogString called %d times", got, arg.calls)
	}
}

func TestPreparedArgumentsAcrossWriters(t *testing.T) {
	var plain, color bytes.Buffer
	writer := func(name string, dst *bytes.Buffer, colorize bool) EventWriter {
		w := NewEventWriterBase(name, "memory", WriterMode{Level: INFO, Flags: FlagsFromBits(0), Colorize: colorize})
		w.OutputWriteCloser = util.NopCloser{Writer: dst}
		return w
	}
	logger := NewLoggerWithWriters(t.Context(), "router", writer("plain", &plain, false), writer("terminal", &color, true))
	defer logger.Close()
	const rawURL = "https://user:secret@example.org/settings?token=private#detail"
	label := NewColoredValue("GET", FgBlue)
	value := new(countedLogValue)
	urlArg := NewColoredValue(rawURL, FgGreen)
	args := []any{label, urlArg, NewColoredValue(value, FgYellow), rawURL, (*ColoredValue)(nil)}
	event := &Event{Level: INFO, Caller: "HTTPRequest"}
	logger.Log(0, event, "%v %v %v %v %v", args...)
	logger.Close()
	const want = "GET https://example.org/settings safe https://example.org/settings <nil>"
	const ansi = "\x1b[34mGET\x1b[0m \x1b[32mhttps://example.org/settings\x1b[0m \x1b[33msafe\x1b[0m https://example.org/settings <nil>"
	if value.calls != 1 || args[0] != label || args[1] != urlArg || urlArg.Value() != rawURL || args[3] != rawURL {
		t.Fatal("formatted twice or changed caller-owned arguments")
	}
	if event.MsgSimpleText != want || plain.String() != want+"\n" || color.String() != ansi+"\n" {
		t.Fatalf("plain=%q color=%q", plain.String(), color.String())
	}
	if strings.Contains(event.MsgSimpleText, "\x1b") || event.msgArgs != nil {
		t.Fatal("caller event retained formatting state")
	}
}
