package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/modules/web/routing"
)

func TestWorkspaceHandlerFuncInfo(t *testing.T) {
	auth := new(authService)
	method := (*authService).getWorkspaceSettings
	for _, fn := range []any{auth.getWorkspaceSettings, method} {
		pc := reflect.ValueOf(fn).Pointer()
		f := runtime.FuncForPC(pc)
		t.Logf("%T pc=%#x symbol=%s info=%s", fn, pc, f.Name(), routing.GetFuncInfo(fn))
	}
	// Verify the declaration, even when the checkout path is trimmed or lines move.
	src, err := os.ReadFile("workspace.go")
	if err != nil {
		t.Fatal(err)
	}
	offset := bytes.Index(src, []byte("func (a *authService) getWorkspaceSettings("))
	if offset < 0 {
		t.Fatal("missing declaration")
	}
	line := 1 + bytes.Count(src[:offset], []byte("\n"))
	info := routing.GetFuncInfo(method).String()
	if !strings.Contains(info, fmt.Sprintf("workspace.go:%d(", line)) || !strings.HasSuffix(info, ".(*authService).getWorkspaceSettings)") {
		t.Fatalf("wrong declaration: %s", info)
	}
}

func TestWorkspaceRouterFuncInfo(t *testing.T) {
	var router, access bytes.Buffer
	capture := func(name string, buf *bytes.Buffer) *log.LoggerImpl {
		w := log.NewEventWriterConsole(name, log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
		w.Base().OutputWriteCloser = util.NopCloser{Writer: buf}
		l := log.NewLoggerWithWriters(t.Context(), name, w)
		t.Cleanup(l.Close)
		return l
	}
	routerLog := capture("router", &router)
	logs := httpLoggers{router: routing.LogPrinter(routerLog), access: capture("access", &access)}
	a := &authService{store: settingsStore{scenario: "no grant"}, timeout: time.Second, frontendURL: "http://localhost", cookieOnly: true}
	handler := ingress(config{Environment: "local"}, logs, newRouter(a, http.NotFound))
	const path = "/api/v1/me/workspaces/42/settings"
	var id string
	for _, tc := range []struct {
		path   string
		status int
		origin string
	}{
		{path, 200, ""}, {path, 403, "https://other.invalid"}, {"/health", 200, ""}, {"/unknown", 404, ""},
	} {
		req := httptest.NewRequest("GET", tc.path+"?probe=PRIVATE", nil)
		if tc.path == path {
			req.Header.Set(sessionSelectorHeader, "5")
			req.AddCookie(&http.Cookie{Name: "bescom-local-session", Value: strings.Repeat("A", 43)})
			req.AddCookie(&http.Cookie{Name: "bescom-local-context", Value: strings.Repeat("B", 42) + "A"})
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if tc.status == 200 && tc.path == path {
			id = w.Header().Get("X-Request-ID")
		}
		if w.Code != tc.status {
			t.Fatalf("%s: %d", tc.path, w.Code)
		}
	}
	routerLog.Close()
	logs.access.Close()
	got := router.String()
	t.Log(got)
	label := " @ " + routing.GetFuncInfo((*authService).getWorkspaceSettings).String()
	first, _, _ := strings.Cut(got, "\n")
	want := regexp.MustCompile(`^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2} HTTPRequest \[I\] router: completed GET /api/v1/me/workspaces/42/settings for 192\.0\.2\.1:1234, 200 OK in [0-9]+\.[0-9]ms` + regexp.QuoteMeta(label) + "$")
	if len(id) != 32 || !want.MatchString(first) || strings.Count(got, label) != 1 || strings.Count(got, "router: completed") != 4 || strings.Contains(got, "request_id=") {
		t.Fatal("unexpected Workspace Settings completion", got)
	}
	if !strings.Contains(got, " @ "+routing.GetFuncInfo(healthHandler).String()) {
		t.Fatal("health handler missing from router output", got)
	}
	if !strings.Contains(got, "[E] router: completed GET /api/v1/me/workspaces/42/settings for 192.0.2.1:1234, 403 Forbidden in ") ||
		!strings.Contains(got, "[E] router: completed GET unmatched for 192.0.2.1:1234, 404 Not Found in ") {
		t.Fatal(got)
	}
	if !strings.Contains(access.String(), `route="GET /api/v1/me/workspaces/{id}/settings" status=200 aborted=false written_bytes=`) || !strings.Contains(access.String(), "request_id="+id) {
		t.Fatal("missing access record", access.String())
	}
	if strings.Contains(access.String(), " @ ") || strings.Contains(access.String(), "getWorkspaceSettings") || strings.Contains(got+access.String(), "PRIVATE") || strings.Contains(access.String(), "/42/") {
		t.Fatal("unexpected handler or raw request data")
	}
}

// Measure EndEvent production with a live worker, excluding terminal I/O.
// Use -benchtime=800x to stay below the default queue capacity even if the
// scheduler does not run the worker until the loop finishes.
func BenchmarkWorkspaceCompleted(b *testing.B) {
	benchmarkWorkspaceCompleted(b, log.INFO, false)
}

func BenchmarkWorkspaceCompletedColor(b *testing.B) {
	benchmarkWorkspaceCompleted(b, log.INFO, true)
}

func BenchmarkWorkspaceCompletedMixed(b *testing.B) {
	benchmarkWorkspaceCompleted(b, log.INFO, false, true)
}

func BenchmarkWorkspaceCompletedFiltered(b *testing.B) {
	benchmarkWorkspaceCompleted(b, log.WARN, false)
}

func benchmarkWorkspaceCompleted(b *testing.B, level log.Level, colors ...bool) {
	b.ReportAllocs()
	var writers []log.EventWriter
	for i, color := range colors {
		w := log.NewEventWriterConsole(fmt.Sprintf("console-%d", i), log.WriterMode{
			Level: level, Colorize: color, WriterOption: log.WriterConsoleOption{Stderr: true},
		})
		w.Base().OutputWriteCloser = util.NopCloser{Writer: io.Discard}
		writers = append(writers, w)
	}
	logger := log.NewLoggerWithWriters(b.Context(), "router", writers...)
	printEvent := routing.LogPrinter(logger)
	r := routing.RequestLog{
		RequestRecordInfo: routing.RequestRecordInfo{
			Method: "GET", Path: "/api/v1/me/workspaces/42/settings", RemoteAddr: "127.0.0.1:54321", Pattern: "GET /api/v1/me/workspaces/{id}/settings",
			FuncInfo: routing.GetFuncInfo((*authService).getWorkspaceSettings),
		},
		ID: "0123456789abcdef0123456789abcdef", Status: 200, WrittenBytes: 141,
		Elapsed: 10499620 * time.Nanosecond,
	}
	for b.Loop() {
		printEvent(routing.EndEvent, r)
	}
	logger.Close()
	var dropped uint64
	for _, w := range writers {
		dropped += w.Base().Dropped()
	}
	b.ReportMetric(float64(dropped), "dropped")
}

// Keep the business response identical when comparing the direct handler
// with the registered method. Both execute the same rate-limit check.
func TestRouterReauth429(t *testing.T) {
	for _, registered := range []bool{false, true} {
		t.Run(fmt.Sprintf("registered=%t", registered), func(t *testing.T) {
			var out bytes.Buffer
			writer := log.NewEventWriterConsole("router", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
			writer.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
			logger := log.NewLoggerWithWriters(t.Context(), "router", writer)
			a := &authService{store: rejectedStore{}, timeout: time.Second, frontendURL: "http://localhost", cookieOnly: true}
			next := newRouter(a, http.NotFound)
			level, handler := "[I]", routing.GetFuncInfo((*authService).reauthenticate).String()
			if !registered {
				mux := http.NewServeMux()
				mux.HandleFunc("POST /api/v1/auth/reauth", a.reauthenticate)
				next = a.sessionTransport(captureMatchedRoute(mux))
				level, handler = "[E]", "unknown-handler"
			}
			req := settingsWriteRequest(t, a.frontendURL)
			req.Method, req.URL.Path = http.MethodPost, "/api/v1/auth/reauth"
			req.Header.Set("Origin", a.frontendURL)
			req.Header.Set("Content-Type", "application/json")
			req.Body = io.NopCloser(strings.NewReader(`{"purpose":"change_password","currentPassword":"PRIVATE"}`))
			w := httptest.NewRecorder()
			ingress(config{Environment: "local"}, httpLoggers{router: routing.LogPrinter(logger)}, next).ServeHTTP(w, req)
			logger.Close()
			if w.Code != 429 || w.Header().Get("Retry-After") != "900" || w.Body.String() != "{\"status\":\"try_later\"}\n" {
				t.Fatal(w.Code, w.Body.String())
			}
			got := out.String()
			if strings.Count(got, "\n") != 1 || !strings.Contains(got, level+" router: completed POST /api/v1/auth/reauth for unknown, 429 Too Many Requests in ") ||
				!strings.HasSuffix(got, " @ "+handler+"\n") || strings.Contains(got, "PRIVATE") {
				t.Fatal(got)
			}
		})
	}
}

// BenchmarkWorkspaceSettingsPostgres includes ingress, session and SQL.
// Use a disposable BESCOM_TEST_POSTGRES_URL and -benchtime=100x.
func BenchmarkWorkspaceSettingsPostgres(b *testing.B) {
	benchmarkSettingsRouter(b, log.INFO, true)
}

func BenchmarkWorkspaceSettingsPostgresDisabled(b *testing.B) {
	benchmarkSettingsRouter(b, log.NONE, true)
}

func BenchmarkWorkspaceSettingsPostgresFiltered(b *testing.B) {
	benchmarkSettingsRouter(b, log.WARN, true)
}

// Use -benchtime=800x with this in-memory fixture to exclude SQL latency.
func BenchmarkWorkspaceSettingsRouter(b *testing.B) {
	for _, tc := range []struct {
		name  string
		level log.Level
	}{
		{"Disabled", log.NONE}, {"Filtered", log.WARN}, {"Info", log.INFO},
	} {
		b.Run(tc.name, func(b *testing.B) { benchmarkSettingsRouter(b, tc.level, false) })
	}
}

type routerBenchmarkOutput struct{ lines int }

func (out *routerBenchmarkOutput) Write(p []byte) (int, error) {
	out.lines += bytes.Count(p, []byte("\n"))
	return len(p), nil
}

func benchmarkSettingsRouter(b *testing.B, level log.Level, postgres bool) {
	b.ReportAllocs()
	cfg := config{Environment: "local"}
	a := &authService{store: settingsStore{scenario: "no grant"}, timeout: 2 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	if postgres {
		c, pool := settingsTestPool(b, b.Context(), nil)
		cfg = c
		a.store = db.NewStore(pool)
	}
	var logs httpLoggers
	var output routerBenchmarkOutput
	// NONE here means no router writer, printer or manager, as for an empty MODE.
	if level != log.NONE {
		w := log.NewEventWriterConsole("console", log.WriterMode{Level: level, WriterOption: log.WriterConsoleOption{Stderr: true}})
		w.Base().OutputWriteCloser = util.NopCloser{Writer: &output}
		logger := log.NewLoggerWithWriters(b.Context(), "router", w)
		logs.router = routing.LogPrinter(logger)
		logs.requests = &routing.LoggerRequestManager{}
		defer func() {
			logger.Close()
			if n := w.Base().Dropped(); n != 0 {
				b.Fatalf("dropped %d router events", n)
			}
			want := 0
			if level == log.INFO {
				want = b.N + 1 // includes warm-up
			}
			if output.lines != want {
				b.Fatalf("router lines=%d, want %d", output.lines, want)
			}
		}()
	}
	h := ingress(cfg, logs, newRouter(a, http.NotFound))
	req := settingsWriteRequest(b, "http://localhost")
	req.URL.RawQuery = ""
	req.RemoteAddr = "127.0.0.1:54321"
	req.RequestURI = req.URL.RequestURI()
	hit := func() *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req.Clone(b.Context()))
		if rr.Code != 200 || (postgres && rr.Body.Len() != 141) || rr.Body.Len() == 0 || len(rr.Header().Get("X-Request-ID")) != 32 {
			b.Fatalf("code=%d bytes=%d", rr.Code, rr.Body.Len())
		}
		return rr
	}
	first := hit().Body.Bytes()
	for b.Loop() {
		if !bytes.Equal(hit().Body.Bytes(), first) {
			b.Fatal("response changed")
		}
	}
}
