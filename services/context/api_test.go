package context_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/routers/common"
	"github.com/datvtph41107/bescom/services/context"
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
			var output bytes.Buffer
			writer := log.NewEventWriterBase("api", "memory", log.WriterMode{Level: log.ERROR})
			writer.OutputWriteCloser = util.NopCloser{Writer: &output}
			stop := log.StartDefault(writer)
			defer stop()
			h := common.RequestContextHandler()(context.APIContexter()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				ctx := context.GetAPIContext(r)
				if tc.committed {
					ctx.JSON(http.StatusOK, map[string]bool{"ok": true})
				}
				settingsError(ctx, tc.status, tc.msg)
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
			if resp.StatusCode != tc.want || string(body) != tc.body || resp.Header.Get("Content-Type") != "application/json;charset=utf-8" || resp.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("status=%d body=%s headers=%v", resp.StatusCode, body, resp.Header)
			}
			got := output.String()
			if tc.diagnostic == "" {
				if got != "" {
					t.Fatal("unexpected log for client error")
				}
			} else if strings.Count(got, "[E]") != 1 || !strings.Contains(got, "api_test.go:") || !strings.Contains(got, "settingsError() [E] APIError "+tc.diagnostic) || strings.Contains(got, "private-") {
				t.Fatalf("expected one safe log at caller, got %q", got)
			}
			t.Logf("HTTP %d %s log=%q", resp.StatusCode, body, strings.TrimSpace(got))
		})
	}
}
