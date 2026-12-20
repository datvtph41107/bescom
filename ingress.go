package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	applog "github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/web/routing"
	appctx "github.com/datvtph41107/bescom/services/context"
)

// Only the server-generated ID is propagated to pgx.
type requestIDKey struct{}

func captureMatchedRoute(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ServeMux sets Pattern on this request copy, including for routes
		// without a handler adapter. Read it only after dispatch.
		defer func() { routing.RecordRoutePattern(r.Context(), r.Pattern) }()
		next.ServeHTTP(w, r)
	})
}

func routerOutcome(aborted, slowReported bool, elapsed, threshold time.Duration) (applog.Level, string) {
	if aborted {
		return applog.WARN, "failed"
	}
	if !slowReported && threshold > 0 && elapsed >= threshold {
		return applog.WARN, "slow_completed"
	}
	return applog.INFO, "completed"
}

type httpLoggers struct {
	router, access *applog.LoggerImpl
	requests       *routing.LoggerRequestManager
}

// One explicitly trusted same-host proxy. It must overwrite, not append,
// forwarding headers. Local mode ignores forwarded client IP entirely.
func ingress(cfg config, logs httpLoggers, next http.Handler) http.Handler {
	origin, _ := url.Parse(cfg.FrontendURL)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var id [16]byte
		_, _ = rand.Read(id[:])
		requestID := hex.EncodeToString(id[:])
		w.Header().Set("X-Request-ID", requestID)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		sw := appctx.WrapResponseWriter(w)
		ctx := context.WithValue(r.Context(), requestIDKey{}, requestID)
		ctx = routing.WithRequestRecord(ctx)
		r = r.WithContext(ctx)
		defer func() {
			// Preserve net/http's abort semantics on panic, without logging a
			// potentially sensitive panic value or reporting a false success.
			failure := recover()
			status := sw.WrittenStatus()
			if status == 0 && failure == nil {
				status = http.StatusOK
			}
			// Log matched route, not raw URL/query/body/headers or tokens.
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
				level, action := routerOutcome(failure != nil, info.SlowReported, elapsed, cfg.RouterSlowThreshold)
				logs.router.Log(0, &applog.Event{Level: level, Caller: "HTTPRequest"},
					"%s method=%s route=%q status=%d aborted=%t duration=%s written_bytes=%d request_id=%s%s",
					action, r.Method, route, status, failure != nil, elapsed, sw.WrittenSize(), requestID, handlerSuffix(info))
			}
			if failure != nil {
				if failure != http.ErrAbortHandler {
					log.Printf("http request_id=%s handler_panic_type=%T", requestID, failure)
				}
				panic(http.ErrAbortHandler)
			}
			if status == 401 || status == 403 || status == 429 {
				log.Printf("security event=request_rejected request_id=%s route=%q status=%d", requestID, route, status)
			}
		}()
		if logs.requests != nil {
			// LIFO: remove the record before completion logging, even on panic.
			end := logs.requests.Track(ctx, requestID)
			defer end()
		}
		if logs.router != nil && logs.router.GetLevel() == applog.TRACE {
			logs.router.Log(0, &applog.Event{Level: applog.TRACE, Caller: "HTTPRequest"},
				"started method=%s request_id=%s", r.Method, requestID)
		}
		if cfg.Environment != "local" {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			forwarded := r.Header.Values("X-Forwarded-For")
			protos := r.Header.Values("X-Forwarded-Proto")
			if err != nil || !net.ParseIP(host).Equal(cfg.TrustedProxyIP) || origin == nil ||
				!strings.EqualFold(r.Host, origin.Host) || len(forwarded) != 1 || len(protos) != 1 || protos[0] != "https" {
				writeStatus(sw, http.StatusForbidden, "invalid_ingress")
				return
			}
			ip := net.ParseIP(forwarded[0])
			if ip == nil {
				writeStatus(sw, http.StatusForbidden, "invalid_ingress")
				return
			}
			r = r.Clone(r.Context())
			r.RemoteAddr = net.JoinHostPort(ip.String(), "0")
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(sw, r)
	})
}

func handlerSuffix(info routing.RequestRecordInfo) string {
	if info.FuncInfo == nil {
		return ""
	}
	return " @ " + info.FuncInfo.String()
}

// The detector can run before dispatch. Only use the captured route template,
// never the HTTP request, response writer or session data.
func (logs httpLoggers) logSlowRequest(id string, info routing.RequestRecordInfo, elapsed time.Duration) {
	route := info.Pattern
	if route == "" {
		route = "unknown"
	}
	logs.router.Log(0, &applog.Event{Level: applog.WARN, Caller: "HTTPRequest"},
		"slow route=%q elapsed=%s request_id=%s%s", route, elapsed, id, handlerSuffix(info))
}
