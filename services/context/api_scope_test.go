package context_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/datvtph41107/bescom/routers/common"
	web "github.com/datvtph41107/bescom/services/context"
)

// Exercise the boundary used by parallelWorkspaceSettings, independently of
// authentication and SQL. The root Settings tests cover those separately.
func TestAPIContextRequestScope(t *testing.T) {
	var previous *web.APIContext
	var calls, cleanups int
	endpoint := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := web.GetAPIContext(r)
		if ctx.Req != r || ctx.Resp != w || web.GetAPIContext(ctx.Req) != ctx {
			t.Fatal("handler lost the current request, writer or APIContext")
		}
		if ctx == previous || ctx.Data["marker"] != nil {
			t.Fatal("request inherited another request's APIContext or data")
		}
		previous = ctx
		calls++
		ctx.AddCleanUp(func() { cleanups++ })
		ctx.Data["marker"] = ctx.Req.PathValue("id")
		ctx.JSON(http.StatusOK, ctx.Data["marker"])
	})

	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/me/workspaces/{id}/settings",
		common.RequestContextHandler()(web.APIContexter()(endpoint)))

	for i, id := range []string{"42", "73"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me/workspaces/"+id+"/settings", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if calls != i+1 || cleanups != i+1 {
			t.Fatalf("workspace %s: calls=%d cleanups=%d, want %d each", id, calls, cleanups, i+1)
		}
		if rec.Code != http.StatusOK || rec.Body.String() != `"`+id+`"` || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("workspace %s: status=%d body=%q headers=%v", id, rec.Code, rec.Body.String(), rec.Header())
		}
	}
}

func TestGetAPIContextRequiresMiddleware(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	defer func() {
		if got := recover(); got != "context: APIContexter must run before GetAPIContext" {
			t.Fatalf("unexpected result without APIContexter: %v", got)
		}
	}()
	web.GetAPIContext(req)
}
