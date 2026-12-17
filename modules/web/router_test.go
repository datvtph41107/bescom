package web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

const settingsPattern = "/api/v1/me/workspaces/{id}/settings"

// Exercise the private engine directly until Router has its own HTTP adapter.
func TestNewRouterIsolation(t *testing.T) {
	a, b := NewRouter(), NewRouter()
	if a == nil || b == nil || a.chiRouter == nil || b.chiRouter == nil || a.chiRouter == b.chiRouter {
		t.Fatal("expected two initialized, independent muxes")
	}
	a.chiRouter.Get(settingsPattern, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s", r.PathValue("id"), r.Pattern)
	})
	for _, tc := range []struct {
		name   string
		router *Router
		method string
		want   int
	}{
		{"matched", a, "GET", 200},
		{"independent", b, "GET", 404},
		{"wrong method", a, "POST", 405},
		{"head without GetHead", a, "HEAD", 405},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1/me/workspaces/42/settings", nil)
			rec := httptest.NewRecorder()
			tc.router.chiRouter.ServeHTTP(rec, req)
			if rec.Code != tc.want || (tc.want == 200 && rec.Body.String() != "42 "+settingsPattern) {
				t.Fatalf("HTTP %d body=%q", rec.Code, rec.Body.String())
			}
			t.Logf("%s %s -> %d %q", tc.method, req.URL.Path, rec.Code, rec.Body.String())
		})
	}
}

func TestNewRouterConcurrentPathValues(t *testing.T) {
	r := NewRouter()
	r.chiRouter.Get(settingsPattern, func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, req.PathValue("id"))
	})
	srv := httptest.NewServer(r.chiRouter)
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 5 * time.Second
	var wg sync.WaitGroup
	for i := 1; i <= 32; i++ {
		wg.Go(func() {
			id := strconv.Itoa(i)
			resp, err := client.Get(srv.URL + "/api/v1/me/workspaces/" + id + "/settings")
			if err != nil {
				t.Error(err)
				return
			}
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			if err != nil || resp.StatusCode != 200 || string(data) != id {
				t.Errorf("id=%s status=%d body=%q err=%v", id, resp.StatusCode, data, err)
			}
		})
	}
	wg.Wait()
}
