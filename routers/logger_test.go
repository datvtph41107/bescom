package routers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
)

func TestRouterLogging(t *testing.T) {
	var info, trace bytes.Buffer
	logger := log.GetLogger("router")
	logger.ReplaceAllWriters(
		log.EventWriter{Mode: log.WriterMode{Level: log.INFO}, Output: &info},
		log.EventWriter{Mode: log.WriterMode{Level: log.TRACE}, Output: &trace},
	)
	t.Cleanup(func() { logger.ReplaceAllWriters() })
	router := NormalRoutes("test", nil)
	router.Get("/empty", func(http.ResponseWriter, *http.Request) {})
	for _, tc := range []struct{ method, path, status, route string }{
		{"GET", "/api/v1/version", "200 OK", "/api/v1/version"},
		{"GET", "/api/v1/missing", "404 Not Found", "/api/v1/*"},
		{"GET", "/missing", "404 Not Found", "unknown-route"},
		{"POST", "/api/v1/version", "405 Method Not Allowed", "/api/v1/*"},
		{"GET", "/empty", "200 OK", "/empty"},
	} {
		trace.Reset()
		info.Reset()
		req := httptest.NewRequest(tc.method, tc.path+"?key=private", nil)
		router.ServeHTTP(httptest.NewRecorder(), req)
		lines := strings.Split(strings.TrimSuffix(trace.String(), "\n"), "\n")
		if len(lines) != 2 || !strings.Contains(lines[0], "HTTPRequest [T] router: started "+tc.method+" "+tc.path+" for ") ||
			!strings.Contains(lines[1], "HTTPRequest [I] router: completed ") || !strings.Contains(lines[1], tc.status+" in ") || !strings.HasSuffix(lines[1], "ms @ "+tc.route) ||
			lines[1]+"\n" != info.String() || strings.Contains(trace.String(), "private") {
			t.Errorf("info=%q trace=%q", info.String(), trace.String())
		}
	}
}

func TestRouterPropagatesPanic(t *testing.T) {
	var out bytes.Buffer
	logger := log.GetLogger("router")
	logger.ReplaceAllWriters(log.EventWriter{Mode: log.WriterMode{Level: log.INFO}, Output: &out})
	t.Cleanup(func() { logger.ReplaceAllWriters() })
	router := NormalRoutes("test", nil)
	router.Get("/panic", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		panic(http.ErrAbortHandler)
	})
	defer func() {
		if p := recover(); p != http.ErrAbortHandler {
			t.Fatalf("panic = %v", p)
		}
		if strings.Count(out.String(), "\n") != 1 || !strings.Contains(out.String(), "HTTPRequest [W] router: failed GET /panic ") {
			t.Fatalf("unexpected log %q", out.String())
		}
	}()
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/panic", nil))
}
