package common_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/datvtph41107/bescom/modules/context"
	"github.com/datvtph41107/bescom/routers"
)

func TestSharedResponse(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/probe", nil)
	rec := httptest.NewRecorder()
	router := routers.NormalRoutes("test", nil)
	router.Get("/probe", func(w http.ResponseWriter, r *http.Request) {
		resp := w.(*context.Response)
		context.APIHandler(func(ctx *context.APIContext) {
			if ctx.Resp != resp || ctx.Req != r || ctx.Written() {
				t.Fatal("unexpected API context")
			}
			ctx.JSON(http.StatusOK, map[string]string{"version": "test"})
		})(w, r)
		if resp.WrittenStatus() != 200 || resp.WrittenSize() != rec.Body.Len() {
			t.Fatal("middleware lost response state")
		}
	})
	router.ServeHTTP(rec, req)
}

func TestRouterResponse(t *testing.T) {
	router := routers.NormalRoutes("test", nil)
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/", 200},
		{"GET", "/api/v1/version", 200},
		{"GET", "/api/v1/unknown", 404},
		{"POST", "/api/v1/version", 405},
	} {
		rec := httptest.NewRecorder()
		resp := context.WrapResponseWriter(rec)
		router.ServeHTTP(resp, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.status || resp.WrittenStatus() != tc.status || resp.WrittenSize() != rec.Body.Len() {
			t.Errorf("%s %s: status=%d recorded=%d bytes=%d", tc.method, tc.path, rec.Code, resp.WrittenStatus(), resp.WrittenSize())
		}
	}
}
