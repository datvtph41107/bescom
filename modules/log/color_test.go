package log

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"
)

var escapes = regexp.MustCompile("\033\\[[0-9;]*m")

func TestColorsNeverChangeTheText(t *testing.T) {
	var before, console, after bytes.Buffer
	l := NewLoggerWithWriters(
		EventWriter{Mode: WriterMode{Level: INFO}, Output: &before},
		EventWriter{Mode: WriterMode{Level: INFO, Colorize: true}, Output: &console},
		EventWriter{Mode: WriterMode{Level: INFO}, Output: &after},
	)
	l.Info("%v %s, %v %v in %v", ColoredMethod("GET"), "/", ColoredStatus(200, 200), ColoredStatus(200, "OK"), ColoredTime(time.Second))
	calls := 0
	l.Error("%s", stringProbe(func() string { calls++; return "plain" }))
	if calls != 1 {
		t.Errorf("message formatted %d times", calls)
	}

	if strings.Contains(before.String(), "\033") || before.String() != after.String() {
		t.Fatalf("file output %q", before.String())
	}
	if got := escapes.ReplaceAllString(console.String(), ""); got != before.String() {
		t.Fatalf("console text %q, want %q", got, before.String())
	}
	for _, want := range []string{"\033[34mGET\033[0m", "\033[32m200\033[0m \033[32mOK\033[0m", "\033[1;31m1000.0ms\033[0m", "\033[1;32m[I]\033[0m", "\033[1;31m[E]\033[0m"} {
		if !strings.Contains(console.String(), want) {
			t.Errorf("console %q lacks %q", console.String(), want)
		}
	}
}
