package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	applog "github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/modules/web/routing"
	appctx "github.com/datvtph41107/bescom/services/context"
)

// captureMatchedRoute records ServeMux's choice on the request used for
// dispatch. The outer ingress may hold a different copy of the request.
// Access and Security always use the route pattern.
func captureMatchedRoute(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ServeMux sets Pattern on this request copy, including for routes
		// without a handler adapter. Read it only after dispatch.
		defer func() { routing.RecordRoutePattern(r.Context(), r.Pattern) }()
		next.ServeHTTP(w, r)
	})
}

// HTTPLoggers holds the server’s request logging state.
type HTTPLoggers struct {
	security *applog.LoggerImpl
	router   routing.Printer
	access   *applog.LoggerImpl
	requests *routing.LoggerRequestManager
}

// The request target is available before routing. Only Settings permits a
// concrete numeric ID. Never copy query strings or arbitrary path segments.
func routerPath(r *http.Request) string {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return ""
	}
	if r.URL.RawPath != "" {
		return ""
	}
	rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/me/workspaces/")
	if !ok {
		return ""
	}
	id, ok := strings.CutSuffix(rest, "/settings")
	if !ok || len(id) > 19 {
		return ""
	}
	if _, valid := workspaceID(id); !valid {
		return ""
	}
	return r.URL.Path
}

// One explicitly trusted same-host proxy. It must overwrite, not append,
// forwarding headers. Local mode ignores forwarded client IP entirely.
func ingressRequest(r *http.Request, cfg *Config, origin *url.URL) (*http.Request, bool) {
	if cfg.Environment != "local" {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		forwarded := r.Header.Values("X-Forwarded-For")
		protos := r.Header.Values("X-Forwarded-Proto")
		if err != nil || !net.ParseIP(host).Equal(cfg.TrustedProxyIP) || origin == nil ||
			!strings.EqualFold(r.Host, origin.Host) || len(forwarded) != 1 || len(protos) != 1 || protos[0] != "https" {
			return r, false
		}
		ip := net.ParseIP(forwarded[0])
		if ip == nil {
			return r, false
		}
		r = r.Clone(r.Context())
		r.RemoteAddr = net.JoinHostPort(ip.String(), "0")
	}
	return r, true
}

func ingress(cfg Config, logs HTTPLoggers, next http.Handler) http.Handler {
	origin, _ := url.Parse(cfg.FrontendURL)
	// Bind the application logger for this server's lifetime, including aborts
	// during shutdown. A later lookup could resolve to synchronous bootstrap.
	app := applog.GetLogger(applog.DEFAULT)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var id [16]byte
		_, _ = rand.Read(id[:])
		requestID := hex.EncodeToString(id[:])
		w.Header().Set("X-Request-ID", requestID)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		sw := appctx.WrapResponseWriter(w)
		ctx := reqctx.WithRequestID(r.Context(), requestID)
		// Resolve the peer once before publishing any event, including TRACE.
		r, valid := ingressRequest(r, &cfg, origin)
		var path, remote string
		if logs.router != nil {
			path = routerPath(r)
			if addr, err := netip.ParseAddrPort(r.RemoteAddr); err == nil && addr.Addr().Zone() == "" {
				remote = r.RemoteAddr
			}
		}
		ctx = routing.WithHTTPRecord(ctx, r.Method, path, remote)
		r = r.WithContext(ctx)
		defer func() {
			// Preserve net/http's abort semantics on panic, without logging a
			// potentially sensitive panic value or reporting a false success.
			failure := recover()
			status := sw.WrittenStatus()
			if status == 0 && failure == nil {
				status = http.StatusOK
			}
			// Route labels for Access and Security never include resource IDs.
			info := routing.GetRequestRecordInfo(ctx)
			route := info.Pattern
			if route == "" {
				route = "unmatched"
			}
			elapsed := time.Since(info.StartTime)
			if logs.access != nil {
				// Keep this fixed allowlist independent of request headers and raw paths.
				logs.access.Log(0, &applog.Event{Level: applog.INFO, Caller: "HTTPAccess"},
					"method=%s route=%q status=%d aborted=%t written_bytes=%d duration_us=%d request_id=%s",
					r.Method, route, status, failure != nil, sw.WrittenSize(), elapsed.Microseconds(), requestID)
			}
			if logs.router != nil {
				info.Pattern = route
				logs.router(routing.EndEvent, routing.RequestLog{
					RequestRecordInfo: info, ID: requestID, Elapsed: elapsed,
					Status: status, Aborted: failure != nil,
					WrittenBytes: sw.WrittenSize(), WriteFailed: sw.WriteFailed(),
				})
			}
			if failure != nil {
				if failure != http.ErrAbortHandler {
					// Resolve only the type here. Passing failure to the logger
					// could invoke a panic value's LogString method.
					app.Log(0, &applog.Event{Level: applog.ERROR},
						"http request_id=%s handler_panic_type=%s", requestID, fmt.Sprintf("%T", failure))
				}
				panic(http.ErrAbortHandler)
			}
			if logs.security != nil && (status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusTooManyRequests) {
				logs.security.Log(0, &applog.Event{Level: applog.WARN, Caller: "HTTPIngress"},
					"security event=request_rejected request_id=%s route=%q status=%d", requestID, route, status)
			}
		}()
		if logs.requests != nil {
			// LIFO: remove the record before completion logging, even on panic.
			end := logs.requests.Track(ctx, requestID)
			defer end()
		}
		if logs.router != nil {
			logs.router(routing.StartEvent, routing.RequestLog{ID: requestID, RequestRecordInfo: routing.RequestRecordInfo{
				Method: r.Method, Path: path, RemoteAddr: remote,
			}})
		}
		if !valid {
			writeStatus(sw, http.StatusForbidden, "invalid_ingress")
			return
		}
		if cfg.Environment != "local" {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(sw, r)
	})
}

func (logs HTTPLoggers) logSlowRequest(id string, info routing.RequestRecordInfo, elapsed time.Duration) {
	logs.router(routing.StillExecutingEvent, routing.RequestLog{RequestRecordInfo: info, ID: id, Elapsed: elapsed})
}
