package routing

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
)

func TestRouterOutcome(t *testing.T) {
	const limit = 3 * time.Second
	known := RequestRecordInfo{FuncInfo: GetFuncInfo(TestRouterOutcome)}
	for _, tc := range []struct {
		name   string
		event  RequestLog
		level  log.Level
		action string
	}{
		{"fast", RequestLog{Status: 200, RequestRecordInfo: known, Elapsed: limit - time.Nanosecond}, log.INFO, "completed"},
		{"threshold", RequestLog{Status: 200, Elapsed: limit}, log.ERROR, "completed"},
		{"above", RequestLog{Status: 200, Elapsed: limit + time.Nanosecond}, log.ERROR, "completed"},
		{"already slow without handler", RequestLog{Status: 200, Elapsed: limit, RequestRecordInfo: RequestRecordInfo{SlowReported: true}}, log.ERROR, "completed"},
		{"401 without handler", RequestLog{Status: 401}, log.ERROR, "completed"},
		{"401 with handler", RequestLog{Status: 401, RequestRecordInfo: known}, log.INFO, "completed"},
		{"403 without handler", RequestLog{Status: 403}, log.ERROR, "completed"},
		{"403 with handler", RequestLog{Status: 403, RequestRecordInfo: known}, log.INFO, "completed"},
		{"404 without handler", RequestLog{Status: 404}, log.ERROR, "completed"},
		{"404 with handler", RequestLog{Status: 404, RequestRecordInfo: known}, log.INFO, "completed"},
		{"401 failed write", RequestLog{Status: 401, WriteFailed: true}, log.ERROR, "completed"},
		{"403 aborted", RequestLog{Status: 403, Aborted: true}, log.WARN, "failed"},
		{"404 missed slow warning", RequestLog{Status: 404, Elapsed: limit}, log.ERROR, "completed"},
		{"429 with handler", RequestLog{Status: 429, RequestRecordInfo: known}, log.INFO, "completed"},
		{"429 without handler", RequestLog{Status: 429}, log.ERROR, "completed"},
		{"client error without handler", RequestLog{Status: 499}, log.ERROR, "completed"},
		{"500 before dispatch", RequestLog{Status: 500}, log.ERROR, "completed"},
		{"500 with handler", RequestLog{RequestRecordInfo: known, Status: 500}, log.INFO, "completed"},
		{"500 after warning", RequestLog{RequestRecordInfo: RequestRecordInfo{FuncInfo: known.FuncInfo, SlowReported: true}, Status: 500, Elapsed: limit}, log.INFO, "completed"},
		{"500 missed slow warning", RequestLog{RequestRecordInfo: known, Status: 500, Elapsed: limit}, log.INFO, "completed"},
		{"503 with handler", RequestLog{RequestRecordInfo: known, Status: 503}, log.INFO, "completed"},
		{"503 after warning", RequestLog{RequestRecordInfo: RequestRecordInfo{FuncInfo: known.FuncInfo, SlowReported: true}, Status: 503, Elapsed: limit}, log.INFO, "completed"},
		{"503 missed slow warning", RequestLog{RequestRecordInfo: known, Status: 503, Elapsed: limit}, log.INFO, "completed"},
		{"503 failed write", RequestLog{RequestRecordInfo: known, Status: 503, WriteFailed: true}, log.INFO, "completed"},
		{"failed 500 with handler", RequestLog{RequestRecordInfo: known, Status: 500, WriteFailed: true}, log.INFO, "completed"},
		{"panic after 500 with handler", RequestLog{RequestRecordInfo: known, Status: 500, Aborted: true}, log.WARN, "failed"},
		{"write error", RequestLog{Status: 200, WriteFailed: true}, log.ERROR, "completed"},
		{"slow write error", RequestLog{Status: 200, Elapsed: limit, WriteFailed: true}, log.ERROR, "completed"},
		{"write error during error response", RequestLog{Status: 500, WriteFailed: true}, log.ERROR, "completed"},
		{"slow server error", RequestLog{Status: 503, Elapsed: limit}, log.ERROR, "completed"},
		{"server error after warning", RequestLog{Status: 599, Elapsed: limit, RequestRecordInfo: RequestRecordInfo{SlowReported: true}}, log.ERROR, "completed"},
		{"aborted before write", RequestLog{Aborted: true}, log.WARN, "failed"},
		{"aborted after write", RequestLog{Status: 200, Aborted: true, Elapsed: limit}, log.WARN, "failed"},
		{"aborted after warning", RequestLog{Status: 200, Aborted: true, Elapsed: limit, RequestRecordInfo: RequestRecordInfo{SlowReported: true}}, log.WARN, "failed"},
		{"aborted server error", RequestLog{Status: 500, Aborted: true}, log.WARN, "failed"},
		{"panic and write error before slow warning", RequestLog{RequestRecordInfo: known, Status: 503, Elapsed: limit, Aborted: true, WriteFailed: true}, log.WARN, "failed"},
		{"inner recovery", RequestLog{Status: 500, RequestRecordInfo: RequestRecordInfo{RecoveredPanic: true}}, log.WARN, "failed"},
	} {
		level, action := routerOutcome(tc.event)
		if level != tc.level || action != tc.action {
			t.Errorf("%s: got %v %s, want %v %s", tc.name, level, action, tc.level, tc.action)
		}
	}
}

func TestCompletedLevelByHandler(t *testing.T) {
	known := GetFuncInfo(TestCompletedLevelByHandler)
	// A route match is not evidence that the adapter ran.
	for status := 100; status < 600; status++ {
		event := RequestLog{Status: status, RequestRecordInfo: RequestRecordInfo{Pattern: "GET /settings"}}
		level, action := routerOutcome(event)
		if level != log.ERROR || action != "completed" {
			t.Fatalf("missing FuncInfo, HTTP %d: got %v %s", status, level, action)
		}
		event.FuncInfo = known
		level, action = routerOutcome(event)
		if level != log.INFO || action != "completed" {
			t.Fatalf("known handler, HTTP %d: got %v %s", status, level, action)
		}
	}
}

func TestCompletedHeadUsesRequestMethod(t *testing.T) {
	var out bytes.Buffer
	w := log.NewEventWriterConsole("router", log.WriterMode{Level: log.INFO, Flags: log.FlagsFromBits(log.Llevelinitial), WriterOption: log.WriterConsoleOption{}})
	w.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
	l := log.NewLoggerWithWriters(t.Context(), "router", w)
	printEvent := LogPrinter(l)
	r := RequestLog{RequestRecordInfo: RequestRecordInfo{Method: "HEAD", Pattern: "GET /settings", RemoteAddr: "[::1]:81", FuncInfo: GetFuncInfo(TestCompletedHeadUsesRequestMethod)}, ID: "abc", Status: 200, Elapsed: 140411 * time.Nanosecond}
	printEvent(EndEvent, r)
	l.Close()
	if got := strings.TrimSpace(out.String()); got != "[I] router: completed HEAD /settings for [::1]:81, 200 OK in 0.1ms @ "+r.FuncInfo.String() {
		t.Fatal(got)
	}
}

func TestRouterFilterBeforeFormatting(t *testing.T) {
	var warnings, errors, info bytes.Buffer
	writer := func(name string, level log.Level, dst *bytes.Buffer) log.EventWriter {
		w := log.NewEventWriterConsole(name, log.WriterMode{
			Level: level, Flags: log.FlagsFromBits(log.Llevelinitial), WriterOption: log.WriterConsoleOption{},
		})
		w.Base().OutputWriteCloser = util.NopCloser{Writer: dst}
		return w
	}
	logger := log.NewLoggerWithWriters(t.Context(), "router", writer("warn", log.WARN, &warnings))
	defer logger.Close()
	printEvent := LogPrinter(logger)
	r := RequestLog{Status: 200, Elapsed: 10 * time.Millisecond, RequestRecordInfo: RequestRecordInfo{
		Method: "GET", Path: "/settings", FuncInfo: GetFuncInfo(TestRouterFilterBeforeFormatting),
	}}
	checkFiltered := func(trigger Event) {
		t.Helper()
		if n := testing.AllocsPerRun(100, func() { printEvent(trigger, r) }); n != 0 {
			t.Errorf("filtered event %d allocated %v times", trigger, n)
		}
	}
	checkFiltered(StartEvent)
	checkFiltered(EndEvent)
	r.Status = 500
	checkFiltered(EndEvent)
	printEvent(StillExecutingEvent, r)
	r.Aborted = true
	printEvent(EndEvent, r)

	logger.ReplaceAllWriters(writer("errors", log.ERROR, &errors))
	checkFiltered(StillExecutingEvent)
	checkFiltered(EndEvent)
	r.Aborted = false
	r.FuncInfo = nil
	printEvent(EndEvent, r)
	logger.AddWriters(writer("info", log.INFO, &info))
	r.FuncInfo = GetFuncInfo(TestRouterFilterBeforeFormatting)
	printEvent(EndEvent, r)
	logger.Close()

	if got := warnings.String(); strings.Count(got, "\n") != 2 || !strings.Contains(got, "[W] router: slow") || !strings.Contains(got, "[W] router: failed") {
		t.Fatalf("WARN output %q", got)
	}
	if got := errors.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, "[E] router: completed") || !strings.Contains(got, "unknown-handler") {
		t.Fatalf("ERROR output %q", got)
	}
	if got := info.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, "[I] router: completed") || !strings.Contains(got, "500 Internal Server Error") {
		t.Fatalf("INFO output %q", got)
	}
}
