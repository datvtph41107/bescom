package main

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/modules/web/routing"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRouterHTTP(t *testing.T) {
	for _, level := range []string{"trace", "debug", "warn", "error", "off"} {
		t.Run(level, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.ini")
			cfg := "[log]\nlogger.router.MODE=router\n[log.router]\nMODE=console\nLEVEL=" + level + "\nPREFIX=\"[router] \"\n"
			if level == "off" {
				cfg = "[log]\nlogger.router.MODE=\n"
			}
			if err := os.WriteFile(path, []byte(cfg), 0600); err != nil {
				t.Fatal(err)
			}
			routerCfg, err := setting.LoadLogConfig(path, log.INFO)
			w := routerCfg.Router.Writer
			if err != nil {
				t.Fatal(err)
			}
			d := log.NewEventWriterConsole("default", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
			stop := log.StartDefault(d)
			defer stop()
			var out bytes.Buffer
			var routerLog *log.LoggerImpl
			if w != nil {
				w.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
				routerLog = log.GetLogger("router")
				routerLog.ReplaceAllWriters(w)
			}
			handler := newRouter(&authService{}, http.NotFound)
			server := httptest.NewServer(ingress(config{Environment: "local"}, httpLoggers{router: routing.LogPrinter(routerLog, routerCfg.Router.SlowThreshold)}, handler))
			defer server.Close()
			var ids []string
			for _, tc := range []struct {
				path   string
				status int
				route  string
			}{
				{"/health?token=PRIVATE", 200, "GET /health"},
				{"/unknown/PRIVATE", 404, "unmatched"},
			} {
				resp, err := server.Client().Get(server.URL + tc.path)
				if err != nil {
					t.Fatal(err)
				}
				body, err := io.ReadAll(resp.Body)
				resp.Body.Close()
				if err != nil || resp.StatusCode != tc.status {
					t.Fatal(err, resp.StatusCode)
				}
				id := resp.Header.Get("X-Request-ID")
				if len(id) != 32 {
					t.Fatal("missing request id")
				}
				t.Logf("%s %s id=%s body=%q", tc.route, resp.Status, id, body)
				ids = append(ids, id)
			}
			server.Close()
			if !stop() {
				t.Fatal("drain timeout")
			}
			got := out.String()
			t.Log(got)
			if level == "off" {
				if got != "" {
					t.Fatal(got)
				}
				return
			}
			for _, id := range ids {
				if strings.Contains(got, id) {
					t.Fatal("router printed request ID")
				}
			}
			if strings.Contains(got, "request_id=") || strings.Contains(got, "PRIVATE") || strings.Contains(got, "token=") ||
				strings.Count(got, "[E] router: completed GET unmatched for 127.0.0.1:") != 1 || !strings.Contains(got, ", 404 Not Found in ") {
				t.Fatal(got)
			}
			if level == "warn" || level == "error" {
				if strings.Count(got, "\n") != 1 {
					t.Fatal(got)
				}
				return
			}
			if strings.Count(got, "completed ") != 2 || !strings.Contains(got, "[I] router: completed GET /health for 127.0.0.1:") || !strings.Contains(got, ", 200 OK in ") {
				t.Fatal(got)
			}
			if (level == "trace" && strings.Count(got, "started ") != 2) || (level != "trace" && strings.Contains(got, "started ")) {
				t.Fatal(got)
			}
		})
	}
}

func TestRouterEndStates(t *testing.T) {
	var out bytes.Buffer
	w := log.NewEventWriterConsole("router", log.WriterMode{Level: log.INFO, WriterOption: log.WriterConsoleOption{Stderr: true}})
	w.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
	logger := log.NewLoggerWithWriters(t.Context(), "router", w)
	defer logger.Close()
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/empty":
			return
		case "/body":
			_, _ = w.Write([]byte("ok"))
		case "/early":
			w.WriteHeader(103)
			w.WriteHeader(204)
		case "/panic":
			panic("PRIVATE")
		case "/abort":
			w.WriteHeader(202)
			panic(http.ErrAbortHandler)
		}
	})
	s := httptest.NewServer(ingress(config{Environment: "local"}, httpLoggers{router: routing.LogPrinter(logger, 0)}, next))
	// One attempt per case: a reused connection may retry GET after a panic.
	s.Client().Transport.(*http.Transport).DisableKeepAlives = true
	defer s.Close()
	for _, tc := range []struct {
		path string
		code int
	}{{"/empty", 200}, {"/body", 200}, {"/early", 204}, {"/panic", 0}, {"/abort", 0}} {
		resp, err := s.Client().Get(s.URL + tc.path)
		if err != nil {
			if tc.code != 0 {
				t.Fatal(err)
			}
			continue
		}
		resp.Body.Close()
		if tc.code == 0 || resp.StatusCode != tc.code {
			t.Fatal(tc.path, resp.Status)
		}
	}
	s.Close()
	logger.Close()
	got := out.String()
	if strings.Contains(got, "PRIVATE") || strings.Count(got, ", 200 OK in ") != 2 || !strings.Contains(got, ", 204 No Content in ") || strings.Count(got, "[W] router: failed") != 2 || strings.Count(got, ", panic in ") != 2 || strings.Count(got, "@ unknown-handler, err=aborted") != 2 || strings.Contains(got, "status=") {
		t.Fatal(got)
	}
}

func TestWorkspaceRouterPeer(t *testing.T) {
	const path = "/api/v1/me/workspaces/42/settings"
	for _, tc := range []struct {
		name, env, peer, forwarded, want string
		status                           int
	}{
		{"ignore spoofed header", "local", "192.0.2.10:5000", "203.0.113.20", "192.0.2.10:5000", 200},
		{"direct IPv6", "local", "[2001:db8::1]:5123", "", "[2001:db8::1]:5123", 200},
		{"trusted proxy", "prod", "127.0.0.1:1234", "203.0.113.20", "203.0.113.20:0", 200},
		{"trusted IPv6", "prod", "127.0.0.1:1234", "2001:db8::a", "[2001:db8::a]:0", 200},
		{"untrusted proxy", "prod", "192.0.2.10:5050", "203.0.113.20", "192.0.2.10:5050", 403},
		{"invalid chain", "prod", "127.0.0.1:1234", "203.0.113.20, 192.0.2.1", "127.0.0.1:1234", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			w := log.NewEventWriterConsole("router", log.WriterMode{Level: log.TRACE, WriterOption: log.WriterConsoleOption{Stderr: true}})
			w.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
			logger := log.NewLoggerWithWriters(t.Context(), "router", w)
			logs := httpLoggers{router: routing.LogPrinter(logger, 0)}
			cfg := config{Environment: tc.env, FrontendURL: "https://example.com", TrustedProxyIP: net.ParseIP("127.0.0.1")}
			a := &authService{store: settingsStore{scenario: "no grant"}, timeout: time.Second, frontendURL: cfg.FrontendURL, cookieOnly: true}
			req := httptest.NewRequest(http.MethodGet, cfg.FrontendURL+path+"?token=private", nil)
			req.Header.Set(sessionSelectorHeader, "5")
			req.AddCookie(&http.Cookie{Name: "__Host-bescom-session", Value: strings.Repeat("A", 43)})
			req.AddCookie(&http.Cookie{Name: "__Host-bescom-context", Value: strings.Repeat("B", 42) + "A"})
			req.RemoteAddr = tc.peer
			req.Header.Set("X-Forwarded-Proto", "https")
			req.Header.Set("X-Forwarded-For", tc.forwarded)
			req.Header.Set("X-Request-ID", "client-marker")
			resp := httptest.NewRecorder()
			ingress(cfg, logs, newRouter(a, http.NotFound)).ServeHTTP(resp, req)
			logger.Close()
			got := out.String()
			t.Log(got)
			id := resp.Header().Get("X-Request-ID")
			if resp.Code != tc.status || len(id) != 32 || strings.Count(got, " GET "+path+" for "+tc.want) != 2 || !strings.Contains(got, "router: started   ") || !strings.Contains(got, "router: completed ") {
				t.Fatal(resp.Code, got)
			}
			for _, unsafe := range []string{"token", "private", "client-marker", "request_id=", id} {
				if strings.Contains(got, unsafe) {
					t.Fatal(got)
				}
			}
			if tc.want == tc.peer && strings.Contains(got, "203.0.113.20") {
				t.Fatal("untrusted address", got)
			}
		})
	}
}

func TestRouterPathAllowlist(t *testing.T) {
	for _, p := range []string{"/api/v1/me/workspaces/PRIVATE/settings", "/api/v1/me/workspaces/042/settings", "/api/v1/me/workspaces/%34%32/settings", "/api/v1/me/workspaces/42/settings/PRIVATE", "/api/v1/me/workspaces/42%0aPRIVATE/settings", "/api/v1/profiles/PRIVATE", "/unknown/PRIVATE"} {
		req := httptest.NewRequest("GET", p, nil)
		if got := routerPath(req); got != "" {
			t.Fatalf("unsafe display path %q", got)
		}
	}
}

// A closed pool makes verifySchema fail deterministically without a database.
// The readiness response is complete even though the service is unavailable.
func TestReadyCompleted503(t *testing.T) {
	pool, err := pgxpool.New(t.Context(), "postgres://localhost/unused?pool_min_conns=0&pool_min_idle_conns=0")
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()
	ready := readyHandler(pool, time.Second)
	registered := newRouter(&authService{}, ready)
	direct := http.NewServeMux()
	direct.HandleFunc("GET /ready", ready)
	for _, tc := range []struct {
		name                   string
		handler                http.Handler
		level                  log.Level
		wantLevel, wantHandler string
	}{
		{"registered", registered, log.INFO, "[I]", routing.GetFuncInfo(ready).String()},
		{"filtered at warn", registered, log.WARN, "", ""},
		{"filtered at error", registered, log.ERROR, "", ""},
		{"no metadata", captureMatchedRoute(direct), log.ERROR, "[E]", "unknown-handler"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			writer := log.NewEventWriterConsole("router", log.WriterMode{Level: tc.level, WriterOption: log.WriterConsoleOption{Stderr: true}})
			writer.Base().OutputWriteCloser = util.NopCloser{Writer: &out}
			logger := log.NewLoggerWithWriters(t.Context(), "router", writer)
			logs := httpLoggers{router: routing.LogPrinter(logger, 0)}
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/ready", nil)
			ingress(config{Environment: "local"}, logs, tc.handler).ServeHTTP(w, req)
			logger.Close()
			if w.Code != http.StatusServiceUnavailable || w.Body.String() != "{\"status\":\"not ready\"}\n" || w.Header().Get("Cache-Control") != "no-store" || len(w.Header().Get("X-Request-ID")) != 32 {
				t.Fatal(w.Code, w.Body.String(), w.Header())
			}
			got := out.String()
			if tc.wantLevel == "" {
				if got != "" {
					t.Fatal("filtered completion reached output", got)
				}
				return
			}
			if strings.Count(got, "\n") != 1 || !strings.Contains(got, tc.wantLevel+" router: completed GET /ready for "+req.RemoteAddr+", 503 Service Unavailable in ") ||
				!strings.HasSuffix(got, "ms @ "+tc.wantHandler+"\n") {
				t.Fatal(got)
			}
		})
	}
}
