package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/web/routing"
)

// Pause inside sessionTx so a second goroutine can inspect the in-flight
// request without touching the request, response writer or session data.
type recordProbeStore struct {
	settingsStore
	entered chan routing.RequestRecordInfo
	release chan struct{}
}

func (s recordProbeStore) GetSessionUser(ctx context.Context, hash []byte) (db.User, error) {
	s.entered <- routing.GetRequestRecordInfo(ctx)
	select {
	case <-s.release:
		return s.settingsStore.GetSessionUser(ctx, hash)
	case <-ctx.Done():
		return db.User{}, ctx.Err()
	}
}

func TestWorkspaceRequestRecord(t *testing.T) {
	t.Run("live", func(t *testing.T) { testWorkspaceRequestRecord(t, false) })
	t.Run("parallel", func(t *testing.T) { testWorkspaceRequestRecord(t, true) })
}

func testWorkspaceRequestRecord(t *testing.T, parallel bool) {
	store := recordProbeStore{settingsStore: settingsStore{scenario: "no grant"}, entered: make(chan routing.RequestRecordInfo, 1), release: make(chan struct{})}
	a := &authService{store: store, timeout: 5 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	next := newRouter(a, http.NotFound)
	want := routing.GetFuncInfo((*authService).getWorkspaceSettings)
	if parallel {
		mux := http.NewServeMux()
		mux.Handle("GET /api/v1/me/workspaces/{id}/settings", a.parallelWorkspaceSettings())
		next = captureMatchedRoute(mux)
		want = routing.GetFuncInfo((*authService).getWorkspaceSettingsAPI)
	}
	boundary := make(chan context.Context, 1)
	handler := ingress(config{Environment: "local"}, httpLoggers{}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if info := routing.GetRequestRecordInfo(ctx); !info.HasRecord || info.FuncInfo != nil || info.Pattern != "" {
			t.Errorf("before dispatch: %+v", info)
		}
		boundary <- ctx
		next.ServeHTTP(w, r)
	}))
	req := httptest.NewRequest("GET", "/api/v1/me/workspaces/42/settings?token=PRIVATE", nil)
	req.Header.Set(sessionSelectorHeader, "5")
	req.AddCookie(&http.Cookie{Name: "bescom-local-session", Value: strings.Repeat("A", 43)})
	req.AddCookie(&http.Cookie{Name: "bescom-local-context", Value: strings.Repeat("B", 42) + "A"})
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { defer close(done); handler.ServeHTTP(w, req) }()
	var inside routing.RequestRecordInfo
	select {
	case inside = <-store.entered:
	case <-done:
		t.Fatalf("handler returned before session lookup: %d", w.Code)
	}
	ctx := <-boundary
	active := routing.GetRequestRecordInfo(ctx)
	close(store.release)
	<-done
	after := routing.GetRequestRecordInfo(ctx)
	if w.Code != 200 || !active.HasRecord || active.StartTime.IsZero() || active.Pattern != "GET /api/v1/me/workspaces/{id}/settings" || active.FuncInfo != want || active != inside || active != after {
		t.Fatalf("status=%d inside=%+v active=%+v after=%+v", w.Code, inside, active, after)
	}
	t.Logf("during GetSessionUser and on return: pattern=%q handler=%s status=%d", active.Pattern, active.FuncInfo, w.Code)
}
