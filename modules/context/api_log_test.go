package context_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/context"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
)

func TestAPIErrorUsesConfiguredManager(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("conf", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("conf/app.ini", []byte("[log]\nMODE = file\nLEVEL = Error\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldAddr, oldPort := setting.HTTPAddr, setting.HTTPPort
	t.Cleanup(func() {
		_ = log.GetManager().Close()
		setting.HTTPAddr, setting.HTTPPort = oldAddr, oldPort
	})
	if err := setting.Load(); err != nil {
		t.Fatal(err)
	}
	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	ctx := context.APIContext{Base: context.NewBaseContext(resp, req)}
	_, _, line, _ := runtime.Caller(0)
	ctx.APIError(http.StatusInternalServerError, "database unavailable")
	if err := log.GetManager().Close(); err != nil {
		t.Fatal(err)
	}
	if resp.Code != 500 || strings.TrimSpace(resp.Body.String()) != `{"message":"Internal Server Error"}` {
		t.Fatalf("unexpected public response: %d %s", resp.Code, resp.Body.String())
	}
	body, err := os.ReadFile("bescom.log")
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("api_log_test.go:%d:TestAPIErrorUsesConfiguredManager() [E] APIError: database unavailable", line+1)
	if strings.Count(string(body), "\n") != 1 || !strings.HasSuffix(strings.TrimSpace(string(body)), want) {
		t.Fatalf("unexpected log: %q", body)
	}
}
