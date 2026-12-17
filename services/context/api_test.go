package context_test

import (
	"bytes"
	stdctx "context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/routers/common"
	"github.com/datvtph41107/bescom/services/context"
	"github.com/jackc/pgx/v5"
)

// Keep this caller outside services/context so the log must identify the
// handler, not APIError or apiError.
func settingsError(ctx *context.APIContext, status int, msg string) {
	ctx.APIError(status, msg)
}

func TestAPIError(t *testing.T) {
	const internal = `{"message":"Internal Server Error","url":""}`
	// StartDefault is process-wide. Exercise one server at a time.
	for _, tc := range []struct {
		name       string
		status     int
		msg        string
		committed  bool
		want       int
		body       string
		diagnostic string
	}{
		{"invalid workspace", 400, "Invalid workspace ID", false, 400, `{"message":"Invalid workspace ID","url":""}`, ""},
		{"missing workspace", 404, "Workspace not found", false, 404, `{"message":"Workspace not found","url":""}`, ""},
		{"database failure", 500, "private-db-error", false, 500, internal, "status=500 committed=false"},
		{"unavailable", 503, "private-host", false, 503, `{"message":"Service Unavailable","url":""}`, "status=503 committed=false"},
		{"unknown server status", 599, "private-custom", false, 599, internal, "status=599 committed=false"},
		{"invalid status", 200, "private-bug", false, 500, internal, "status=500 committed=false"},
		{"late failure", 500, "private-late", true, 200, `{"ok":true}`, "status=500 committed=true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkAPIError(t, func(ctx *context.APIContext) {
				settingsError(ctx, tc.status, tc.msg)
			}, tc.committed, tc.want, tc.body, "settingsError", tc.diagnostic)
		})
	}
}

func settingsInternal(ctx *context.APIContext, err error) {
	ctx.APIErrorInternal(err)
}

func settingsAuto(ctx *context.APIContext, err error) {
	ctx.APIErrorAuto(err)
}

func TestAPIErrorInternal(t *testing.T) {
	const internal = `{"message":"Internal Server Error","url":""}`
	for _, tc := range []struct {
		name             string
		err              error
		auto, committed  bool
		want             int
		body, diagnostic string
	}{
		{"wrapped missing", fmt.Errorf("private-id: %w", util.ErrNotExist), false, false, 404, `{"message":"resource does not exist","url":""}`, ""},
		{"invalid argument", util.ErrInvalidArgument, true, false, 400, `{"message":"invalid argument","url":""}`, ""},
		{"same text", errors.New("resource does not exist"), false, false, 500, internal, "status=500 committed=false cause=unknown"},
		{"unmapped no rows", pgx.ErrNoRows, false, false, 500, internal, "status=500 committed=false cause=unknown"},
		{"mixed", errors.Join(util.ErrNotExist, errors.New("private-db")), false, false, 500, internal, "status=500 committed=false cause=unknown"},
		{"timeout", fmt.Errorf("private-db: %w", stdctx.DeadlineExceeded), false, false, 500, internal, "status=500 committed=false cause=deadline_exceeded"},
		{"refused", fmt.Errorf("private-host: %w", syscall.ECONNREFUSED), true, false, 500, internal, "status=500 committed=false cause=connection_refused"},
		{"canceled after write", stdctx.Canceled, false, true, 200, `{"ok":true}`, "status=500 committed=true cause=canceled"},
		{"nil", nil, false, false, 500, internal, "status=500 committed=false cause=unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fn, caller := settingsInternal, "settingsInternal"
			if tc.auto {
				fn, caller = settingsAuto, "settingsAuto"
			}
			checkAPIError(t, func(ctx *context.APIContext) { fn(ctx, tc.err) }, tc.committed, tc.want, tc.body, caller, tc.diagnostic)
		})
	}
}

func checkAPIError(t *testing.T, call func(*context.APIContext), committed bool, want int, wantBody, caller, diagnostic string) {
	t.Helper()
	var output bytes.Buffer
	writer := log.NewEventWriterBase("api", "memory", log.WriterMode{Level: log.ERROR})
	writer.OutputWriteCloser = util.NopCloser{Writer: &output}
	stop := log.StartDefault(writer)
	defer stop()
	h := common.RequestContextHandler()(context.APIContexter()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		ctx := context.GetAPIContext(r)
		if committed {
			ctx.JSON(http.StatusOK, map[string]bool{"ok": true})
		}
		call(ctx)
	})))
	srv := httptest.NewServer(h)
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 3 * time.Second
	resp, err := client.Get(srv.URL + "/api/v1/me/workspaces/private-id/settings?key=private-query")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	srv.Close()
	if !stop() {
		t.Fatal("logger drain timeout")
	}
	if resp.StatusCode != want || string(body) != wantBody || resp.Header.Get("Content-Type") != "application/json;charset=utf-8" || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("status=%d body=%s headers=%v", resp.StatusCode, body, resp.Header)
	}
	got := output.String()
	if diagnostic == "" {
		if got != "" {
			t.Fatal("unexpected log for client error")
		}
	} else if strings.Count(got, "[E]") != 1 || !strings.Contains(got, "api_test.go:") || !strings.Contains(got, caller+"() [E] APIError "+diagnostic) || strings.Contains(got, "private-") {
		t.Fatalf("expected one safe log at caller, got %q", got)
	}
	t.Logf("HTTP %d %s log=%q", resp.StatusCode, body, strings.TrimSpace(got))
}

func TestAPIErrorNotFound(t *testing.T) {
	for _, tc := range []struct {
		name      string
		msg       []string
		committed bool
		status    int
		body      string
	}{
		{"default", nil, false, 404, `{"message":"not found","url":""}`},
		{"public message", []string{"Workspace not found"}, false, 404, `{"message":"Workspace not found","url":""}`},
		{"explicit empty", []string{""}, false, 404, `{"message":"","url":""}`},
		{"already committed", nil, true, 200, `{"ok":true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkAPIError(t, func(ctx *context.APIContext) { ctx.APIErrorNotFound(tc.msg...) }, tc.committed, tc.status, tc.body, "", "")
		})
	}
}
