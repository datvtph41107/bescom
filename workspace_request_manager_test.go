package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/modules/web/routing"
)

type sessionObservation struct {
	id   string
	info routing.RequestRecordInfo
}

type concurrentSettingsStore struct {
	settingsStore
	entered  chan sessionObservation
	dispatch chan struct{}
	release  chan struct{}
}

func (s concurrentSettingsStore) pause(ctx context.Context, resume <-chan struct{}) error {
	id := reqctx.RequestID(ctx)
	select {
	case s.entered <- sessionObservation{id, routing.GetRequestRecordInfo(ctx)}:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case <-resume:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s concurrentSettingsStore) GetBoundBrowserSession(ctx context.Context, arg db.GetBoundBrowserSessionParams) (db.UserSession, error) {
	if err := s.pause(ctx, s.dispatch); err != nil {
		return db.UserSession{}, err
	}
	return s.settingsStore.GetBoundBrowserSession(ctx, arg)
}

func (s concurrentSettingsStore) GetSessionUser(ctx context.Context, hash []byte) (db.User, error) {
	if err := s.pause(ctx, s.release); err != nil {
		return db.User{}, err
	}
	return s.settingsStore.GetSessionUser(ctx, hash)
}

func TestWorkspaceRequestManager100(t *testing.T) {
	testWorkspaceRequests(t, 0)
}

func TestWorkspaceSlowDetector100(t *testing.T) {
	testWorkspaceRequests(t, time.Second)
}

func testWorkspaceRequests(t *testing.T, threshold time.Duration) {
	t.Helper()
	const n = 100
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	store := concurrentSettingsStore{
		settingsStore: settingsStore{scenario: "no grant"},
		entered:       make(chan sessionObservation, n),
		dispatch:      make(chan struct{}),
		release:       make(chan struct{}),
	}
	dispatch := sync.OnceFunc(func() { close(store.dispatch) })
	release := sync.OnceFunc(func() { close(store.release) })
	a := &authService{store: store, timeout: 30 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	var out bytes.Buffer
	writer := log.NewEventWriterConsole("router", log.WriterMode{Level: log.TRACE, WriterOption: log.WriterConsoleOption{Stderr: true}})
	writer.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
	stop := log.StartDefault(log.NewEventWriterConsole("default", log.WriterMode{Level: log.ERROR, WriterOption: log.WriterConsoleOption{Stderr: true}}))
	defer stop()
	logs := startHTTPLoggers(setting.LogConfig{Router: setting.RouterConfig{Writer: writer, SlowThreshold: threshold}})
	if logs.requests == nil {
		t.Fatal("missing manager")
	}
	handler := ingress(config{Environment: "local", RouterSlowThreshold: threshold}, logs, newRouter(a, http.NotFound))
	srv := httptest.NewServer(handler)
	defer srv.Close()
	defer release()
	defer dispatch()
	client := srv.Client()
	type result struct {
		id     string
		status int
		err    error
	}
	done := make(chan result, n)
	for range n {
		req, err := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/v1/me/workspaces/42/settings", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Request-ID", "client-supplied")
		req.Header.Set(sessionSelectorHeader, "5")
		req.AddCookie(&http.Cookie{Name: "bescom-local-session", Value: strings.Repeat("A", 43)})
		req.AddCookie(&http.Cookie{Name: "bescom-local-context", Value: strings.Repeat("B", 42) + "A"})
		go func() {
			resp, err := client.Do(req)
			if err != nil {
				done <- result{err: err}
				return
			}
			_, err = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			done <- result{resp.Header.Get("X-Request-ID"), resp.StatusCode, err}
		}()
	}
	// Only count during a stable interval. Each handler waits for the test
	// to release it, first in sessionTransport and then inside Settings.
	observe := func(stage string, pattern string, want *routing.FuncInfo) map[string]routing.RequestRecordInfo {
		t.Helper()
		inside := make(map[string]routing.RequestRecordInfo, n)
		for range n {
			select {
			case o := <-store.entered:
				if len(o.id) != 32 || inside[o.id].HasRecord || !o.info.HasRecord || o.info.StartTime.IsZero() || o.info.Pattern != pattern || o.info.FuncInfo != want {
					t.Fatalf("invalid observation %+v", o)
				}
				inside[o.id] = o.info
			case r := <-done:
				t.Fatalf("early response %+v", r)
			case <-ctx.Done():
				t.Fatalf("only %d requests entered", len(inside))
			}
		}

		tracked := 0
		logs.requests.Range(func(id string, info routing.RequestRecordInfo) bool {
			if got, ok := inside[id]; !ok || got != info {
				t.Fatalf("unexpected record %q %+v", id, info)
			}
			tracked++
			return true
		})
		if tracked != n {
			t.Fatalf("tracked %d, want %d", tracked, n)
		}
		t.Logf("%s=%d distinct server IDs, tracked=%d handler=%s", stage, len(inside), tracked, want)
		return inside
	}
	before := observe("GetBoundBrowserSession", "", nil)
	dispatch()
	inside := observe("GetSessionUser", "GET /api/v1/me/workspaces/{id}/settings", routing.GetFuncInfo((*authService).getWorkspaceSettings))
	for id, info := range inside {
		if before[id].StartTime != info.StartTime {
			t.Fatal("request identity changed during dispatch")
		}
	}
	var drained chan error
	if threshold > 0 {
		// Start only once every request is inside Settings. The real ticker
		// can now run without racing the pre-dispatch assertions above.
		warnings := make(chan string, n)
		service, shutdown := context.WithCancel(ctx)
		defer shutdown()
		stopDetector := logs.requests.StartSlowQueryDetector(service, threshold, func(id string, info routing.RequestRecordInfo, elapsed time.Duration) {
			logs.logSlowRequest(id, info, elapsed)
			select {
			case warnings <- id:
			case <-service.Done():
			}
		})
		defer stopDetector()
		seen := make(map[string]bool, n)
		for range n {
			select {
			case id := <-warnings:
				if seen[id] || !inside[id].HasRecord {
					t.Fatalf("unexpected warning %s", id)
				}
				seen[id] = true
			case r := <-done:
				t.Fatalf("premature response %+v", r)
			case <-ctx.Done():
				t.Fatalf("got %d slow warnings", len(seen))
			}
		}
		assertNoTrackedRequests(t, logs.requests)
		shuttingDown := make(chan struct{})
		srv.Config.RegisterOnShutdown(func() { close(shuttingDown) })
		drained = make(chan error, 1)
		shutdown()
		go func() { drained <- srv.Config.Shutdown(ctx) }()
		<-shuttingDown
		stopDetector()
		select {
		case err := <-drained:
			t.Fatalf("server stopped with active handlers: %v", err)
		default:
		}
		t.Logf("warnings=%d detector stopped before releasing handlers", len(seen))
	}
	release()
	for range n {
		r := <-done
		if r.err != nil || r.status != 200 || !inside[r.id].HasRecord {
			t.Fatalf("bad response %+v", r)
		}
		delete(inside, r.id)
	}
	if drained != nil {
		if err := <-drained; err != nil {
			t.Fatal(err)
		}
	}
	srv.Close()
	assertNoTrackedRequests(t, logs.requests)
	if !stop() {
		t.Fatal("drain timeout")
	}
	checkWorkspaceLogs(t, out.String(), before, threshold > 0)
	t.Logf("HTTP 200=%d unmatched IDs=%d tracked=0", n, len(inside))
}

func checkWorkspaceLogs(t *testing.T, got string, before map[string]routing.RequestRecordInfo, slow bool) {
	t.Helper()
	n := len(before)
	label := " @ " + routing.GetFuncInfo((*authService).getWorkspaceSettings).String()
	// Every HTTP/1.1 connection is held open at the barrier. The ports are
	// distinct in this test only. Request IDs remain the internal keys.
	byPeer := make(map[string][]string, n)
	for line := range strings.Lines(got) {
		_, rest, ok := strings.Cut(line, " GET /api/v1/me/workspaces/42/settings for ")
		if !ok || strings.Contains(line, "request_id=") {
			t.Fatalf("invalid log line %q", line)
		}
		peer, _, _ := strings.Cut(strings.TrimSpace(rest), ",")
		byPeer[peer] = append(byPeer[peer], line)
	}
	if len(byPeer) != n {
		t.Fatalf("distinct peers=%d", len(byPeer))
	}
	for id, info := range before {
		lines := byPeer[info.RemoteAddr]
		if len(lines) < 2 || !strings.Contains(lines[0], "router: started ") || !strings.Contains(lines[len(lines)-1], "[I] router: completed ") || !strings.Contains(lines[len(lines)-1], ", 200 OK in ") || !strings.Contains(lines[len(lines)-1], label) {
			t.Fatalf("wrong order %s: %v", id, lines)
		}
		if !slow {
			if len(lines) != 2 {
				t.Fatal("unexpected warning with detector disabled")
			}
			continue
		}
		if len(lines) != 3 || !strings.Contains(lines[1], "[W] router: slow ") || !strings.Contains(lines[1], ", elapsed ") || !strings.Contains(lines[1], label) || strings.Contains(lines[1], "status=") {
			t.Fatalf("invalid slow notification %s", id)
		}
	}
	starts, ends := strings.Count(got, "router: started "), strings.Count(got, "router: completed ")
	if starts != n || ends != n || strings.Contains(got, "client-supplied") {
		t.Fatalf("started=%d completed=%d", starts, ends)
	}
	t.Logf("started=%d completed=%d", starts, ends)
}

func assertNoTrackedRequests(t *testing.T, m *routing.LoggerRequestManager) {
	t.Helper()
	m.Range(func(id string, _ routing.RequestRecordInfo) bool {
		t.Fatalf("request %s still tracked", id)
		return false
	})
}

func TestRequestManagerExit(t *testing.T) {
	if startHTTPLoggers(setting.LogConfig{}).requests != nil {
		t.Fatal("manager created with router logging off")
	}
	for _, tc := range []struct {
		name    string
		failure any
	}{{"rejected", nil}, {"panic", "PRIVATE"}, {"abort", http.ErrAbortHandler}} {
		t.Run(tc.name, func(t *testing.T) {
			m := &routing.LoggerRequestManager{}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			handler := ingress(config{Environment: "local"}, httpLoggers{requests: m}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				cancel()
				// Cancellation alone does not end the handler.
				present := false
				m.Range(func(id string, info routing.RequestRecordInfo) bool {
					present = id == w.Header().Get("X-Request-ID") && info.HasRecord
					return false
				})
				if !present {
					t.Fatal("request gone before handler exit")
				}
				if tc.failure != nil {
					panic(tc.failure)
				}
				w.WriteHeader(http.StatusUnauthorized)
			}))
			w := httptest.NewRecorder()
			defer func() {
				got := recover()
				assertNoTrackedRequests(t, m)
				if tc.failure != nil && got != http.ErrAbortHandler || tc.failure == nil && (got != nil || w.Code != http.StatusUnauthorized) {
					t.Fatalf("panic=%T status=%d", got, w.Code)
				}
			}()
			handler.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "GET", "/", nil))
		})
	}
}

// BenchmarkWorkspaceTracking100 measures a batch, not a single request.
// Hold 100 real ingress records at both session stages. WARN filters the
// successful completion, and no detector runs during the measurement.
func BenchmarkWorkspaceTracking100(b *testing.B) {
	const n = 100
	store := concurrentSettingsStore{
		settingsStore: settingsStore{scenario: "no grant"},
		entered:       make(chan sessionObservation, n),
		dispatch:      make(chan struct{}, n),
		release:       make(chan struct{}, n),
	}
	a := &authService{store: store, timeout: 10 * time.Second, frontendURL: "http://localhost", cookieOnly: true}
	w := log.NewEventWriterConsole("router", log.WriterMode{Level: log.WARN, WriterOption: log.WriterConsoleOption{Stderr: true}})
	w.Base().OutputWriteCloser = util.NopCloser{Writer: io.Discard}
	l := log.NewLoggerWithWriters(b.Context(), "router", w)
	defer l.Close()
	m := new(routing.LoggerRequestManager)
	h := ingress(config{Environment: "local"}, httpLoggers{router: routing.LogPrinter(l), requests: m}, newRouter(a, http.NotFound))
	req := settingsWriteRequest(b, "http://localhost")
	req.RemoteAddr = "127.0.0.1:1234"
	req.URL.RawQuery = ""
	req.RequestURI = req.URL.RequestURI()
	count := func(want int) {
		k := 0
		m.Range(func(_ string, _ routing.RequestRecordInfo) bool {
			k++
			return true
		})
		if k != want {
			b.Fatalf("tracked %d requests, want %d", k, want)
		}
	}
	done := make(chan int, n)
	hit := func() {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req.Clone(b.Context()))
		done <- rr.Code
	}
	for b.Loop() {
		for range n {
			go hit()
		}
		for _, gate := range []chan struct{}{store.dispatch, store.release} {
			for range n {
				select {
				case <-store.entered:
				case code := <-done:
					b.Fatalf("early %d", code)
				}
			}
			count(n)
			for range n {
				gate <- struct{}{}
			}
		}
		for range n {
			if code := <-done; code != 200 {
				b.Fatal(code)
			}
		}
		count(0)
	}
}
