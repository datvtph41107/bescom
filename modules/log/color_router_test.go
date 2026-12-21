package log

import (
	"fmt"
	"testing"
	"time"
)

func TestRouterColors(t *testing.T) {
	check := func(v *ColoredValue, style, text string) {
		t.Helper()
		if got := fmt.Sprintf("%v", v); got != "\x1b["+style+"m"+text+"\x1b[0m" || fmt.Sprint(v.Value()) != text {
			t.Errorf("%q: got %q, want style %s and a plain value", text, got, style)
		}
	}
	for method, style := range map[string]string{
		"GET": "34", "HEAD": "34;2", "POST": "32", "DELETE": "31", "PATCH": "36", "PUT": "33;2", "OPTIONS": "1",
	} {
		check(ColoredMethod(method), style, method)
	}
	for status, style := range map[int]string{
		101: "1", 200: "32", 204: "32", 302: "33", 304: "36", 400: "1;31", 401: "1;35", 403: "1;35", 404: "1;31", 429: "1;31", 500: "1;41", 503: "1;41", 600: "1",
	} {
		check(ColoredStatus(status), style, fmt.Sprint(status))
		check(ColoredStatus(status, "text"), style, "text")
	}
	for _, tc := range []struct {
		elapsed     time.Duration
		style, text string
	}{
		{0, "32", "0.0ms"},
		{10*time.Millisecond - time.Nanosecond, "32", "10.0ms"},
		{10 * time.Millisecond, "1", "10.0ms"},
		{100 * time.Millisecond, "33", "100.0ms"},
		{time.Second, "31;1", "1000.0ms"},
		{5 * time.Second, "41", "5000.0ms"},
		{10 * time.Second, "45", "10000.0ms"},
	} {
		check(ColoredTime(tc.elapsed), tc.style, tc.text)
	}
}

func TestRouterTimestampAndCaller(t *testing.T) {
	event := &Event{Time: time.Date(2026, 12, 21, 8, 30, 45, 123456000, time.FixedZone("ICT", 7*3600)), Caller: "HTTPRequest", Level: INFO, MsgSimpleText: "router: completed"}
	for _, tc := range []struct {
		flags uint32
		want  string
	}{
		{LstdFlags, "2026/12/21 08:30:45 HTTPRequest [I] router: completed\n"},
		{LstdFlags | LUTC | Lmicroseconds, "2026/12/21 01:30:45.123456 HTTPRequest [I] router: completed\n"},
	} {
		mode := WriterMode{Flags: FlagsFromBits(tc.flags)}
		if got := string(EventFormatTextMessage(&mode, event, "")); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
