package routing

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
)

func TestRouterTerminalAndPlainWriters(t *testing.T) {
	var terminal, plain bytes.Buffer
	writer := func(name string, dst *bytes.Buffer, color bool) log.EventWriter {
		w := log.NewEventWriterConsole(name, log.WriterMode{Level: log.TRACE, Colorize: color, WriterOption: log.WriterConsoleOption{Stderr: true}})
		w.Base().OutputWriteCloser = util.NopCloser{Writer: dst}
		return w
	}
	logger := log.NewLoggerWithWriters(t.Context(), "router", writer("terminal", &terminal, true), writer("plain", &plain, false))
	printEvent := LogPrinter(logger)
	r := RequestLog{RequestRecordInfo: RequestRecordInfo{Method: "GET", Path: "/settings", RemoteAddr: "127.0.0.1:1234"}, Elapsed: 3500 * time.Millisecond, ID: "private"}
	printEvent(StartEvent, r)
	printEvent(StillExecutingEvent, r)
	r.Status = 401
	printEvent(EndEvent, r)
	r.FuncInfo = GetFuncInfo(TestRouterTerminalAndPlainWriters)
	r.Elapsed = 150 * time.Millisecond
	r.Status = 500
	printEvent(EndEvent, r)
	r.Aborted = true
	printEvent(EndEvent, r)
	logger.Close()

	ansi := regexp.MustCompile("\x1b\\[[0-9;]+m")
	if strings.Contains(plain.String(), "\x1b") || ansi.ReplaceAllString(terminal.String(), "") != plain.String() {
		t.Fatalf("terminal=%q plain=%q", terminal.String(), plain.String())
	}
	lines := strings.Split(strings.TrimSuffix(terminal.String(), "\n"), "\n")
	if len(lines) != 5 {
		t.Fatal(terminal.String())
	}
	prefix := regexp.MustCompile("^\x1b\\[36m[0-9]{4}/[0-9]{2}/[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2} \x1b\\[0m\x1b\\[32mHTTPRequest\x1b\\[0m ")
	for i, want := range []string{
		"\x1b[1;36m[T]\x1b[0m router: \x1b[1;34mstarted  \x1b[0m",
		"\x1b[1;33m[W]\x1b[0m router: \x1b[1;33mslow     \x1b[0m",
		"\x1b[1;31m[E]\x1b[0m router: \x1b[1;31mcompleted\x1b[0m",
		"\x1b[1;32m[I]\x1b[0m router: \x1b[1;32mcompleted\x1b[0m",
		"\x1b[1;33m[W]\x1b[0m router: \x1b[1;33mfailed   \x1b[0m",
	} {
		line := lines[i]
		if !prefix.MatchString(line) || !strings.HasPrefix(prefix.ReplaceAllString(line, ""), want+" \x1b[34mGET\x1b[0m /settings for 127.0.0.1:1234") || strings.Contains(line, r.ID) {
			t.Errorf("event %d: %q", i, line)
		}
	}
	if !strings.HasSuffix(lines[1], ", elapsed \x1b[31;1m3500.0ms\x1b[0m @ unknown-handler") ||
		!strings.HasSuffix(lines[2], ", \x1b[1;35m401\x1b[0m \x1b[1;35mUnauthorized\x1b[0m in \x1b[31;1m3500.0ms\x1b[0m @ unknown-handler") ||
		!strings.HasSuffix(lines[3], ", \x1b[1;41m500\x1b[0m \x1b[1;41mInternal Server Error\x1b[0m in \x1b[33m150.0ms\x1b[0m @ "+r.FuncInfo.String()) ||
		!strings.HasSuffix(lines[4], ", panic in \x1b[33m150.0ms\x1b[0m @ "+r.FuncInfo.String()+", err=aborted") {
		t.Fatalf("unexpected formatting %q", lines)
	}
}
