package routers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
)

func TestPanicBoundary(t *testing.T) {
	var app, route bytes.Buffer
	for name, out := range map[string]*bytes.Buffer{log.DEFAULT: &app, "router": &route} {
		logger := log.GetLogger(name)
		logger.ReplaceAllWriters(log.EventWriter{Mode: log.WriterMode{Level: log.INFO}, Output: out})
		t.Cleanup(func() { logger.ReplaceAllWriters() })
	}
	for _, tc := range []struct {
		name    string
		written int // status sent before the panic
		cause   any
		status  int
		body    string
		escaped any // panic value left for net/http
		appLogs int
	}{
		{"before response", 0, "secret cause", 500, `{"message":"Internal Server Error"}`, nil, 1},
		{"after response", 201, "secret cause", 201, "", http.ErrAbortHandler, 1},
		{"abort", 0, http.ErrAbortHandler, 200, "", http.ErrAbortHandler, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app.Reset()
			route.Reset()
			router := NormalRoutes("test", nil)
			router.Get("/panic", func(w http.ResponseWriter, _ *http.Request) {
				if tc.written != 0 {
					w.WriteHeader(tc.written)
				}
				panic(tc.cause)
			})
			rec := httptest.NewRecorder()
			var escaped any
			func() {
				defer func() { escaped = recover() }()
				router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic?token=private", nil))
			}()
			// An untouched recorder reports 200.
			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != tc.body || escaped != tc.escaped {
				t.Errorf("status=%d body=%q escaped=%v", rec.Code, rec.Body.String(), escaped)
			}
			if got := strings.Count(app.String(), "PANIC: GET /panic: secret cause"); got != tc.appLogs {
				t.Errorf("cause logged %d times, want %d", got, tc.appLogs)
			}
			if strings.Contains(app.String(), "private") {
				t.Error("query string logged")
			}
			if strings.Count(route.String(), "router: failed") != 1 {
				t.Errorf("router log %q", route.String())
			}
		})
	}
}
