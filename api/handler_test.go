package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Exercise the same constructor as main, including both embedded mail catalogs.
func TestNewHandler(t *testing.T) {
	var unavailable bool
	var checks int
	h, err := NewHandler(settingsStore{}, Config{Environment: "local", DBQueryTimeout: time.Second}, HTTPLoggers{}, func(ctx context.Context) error {
		checks++
		if _, ok := ctx.Deadline(); !ok {
			t.Error("missing readiness deadline")
		}
		if unavailable {
			return errors.New("unavailable")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path  string
		code  int
		body  string
		calls int
	}{
		{"/health", 200, "{\"status\":\"ok\"}\n", 0},
		{"/ready", 200, "{\"status\":\"ready\"}\n", 1},
		{"/ready", 503, "{\"status\":\"not ready\"}\n", 2},
		{"/api/v1/me/workspaces/42/settings", 401, "{\"status\":\"invalid_session\"}\n", 2},
	} {
		unavailable = tc.code == 503
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.code || w.Body.String() != tc.body || checks != tc.calls || len(w.Header().Get("X-Request-ID")) != 32 || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: status=%d body=%q checks=%d headers=%v", tc.path, w.Code, w.Body.String(), checks, w.Header())
		}
	}
}
