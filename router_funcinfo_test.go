package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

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
	logs := httpLoggers{router: routing.LogPrinter(routerLog, 0), access: capture("access", &access)}
	a := &authService{store: settingsStore{scenario: "no grant"}, timeout: time.Second, frontendURL: "http://localhost", cookieOnly: true}
	handler := ingress(config{Environment: "local"}, logs, newRouter(a, http.NotFound))
	const path = "/api/v1/me/workspaces/42/settings"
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
		if w.Code != tc.status {
			t.Fatalf("%s: %d", tc.path, w.Code)
		}
	}
	routerLog.Close()
	logs.access.Close()
	got := router.String()
	t.Log(got)
	label := " @ " + routing.GetFuncInfo((*authService).getWorkspaceSettings).String()
	if strings.Count(got, " @ ") != 1 || !strings.Contains(got, `route="GET /api/v1/me/workspaces/{id}/settings" status=200`) || !strings.HasSuffix(strings.SplitN(got, "\n", 2)[0], label) {
		t.Fatal("handler must appear only on the request reaching Workspace Settings", got)
	}
	if strings.Contains(access.String(), " @ ") || strings.Contains(access.String(), "getWorkspaceSettings") || strings.Contains(got+access.String(), "PRIVATE") || strings.Contains(got+access.String(), "/42/") {
		t.Fatal("unexpected handler or raw request data")
	}
}
