package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	stdlog "log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/util"
)

type ingressOutput struct {
	release <-chan struct{}
	buf     bytes.Buffer
}

func (s *ingressOutput) Write(p []byte) (int, error) {
	<-s.release
	return s.buf.Write(p)
}

type rejectedStore struct{ settingsStore }

func (rejectedStore) ReserveAuthRateLimit(context.Context, db.ReserveAuthRateLimitParams) (int64, error) {
	return 0, nil
}

// The logger resolves LogString before formatting. It must never see this value.
type privatePanic struct{}

func (privatePanic) LogString() string { panic("unexpected LogString call") }

// Own the process loggers for this test. Both outputs stay blocked while
// the requests complete, even with router and access disabled.
func TestIngressSecurityOwnership(t *testing.T) {
	var legacy bytes.Buffer
	defer stdlog.SetOutput(stdlog.Writer())
	stdlog.SetOutput(&legacy)
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		app, security := &ingressOutput{release: release}, &ingressOutput{release: release}
		writer := func(name string, level log.Level, out io.Writer) *log.EventWriterBaseImpl {
			w := log.NewEventWriterBase(name, "memory", log.WriterMode{Level: level, Flags: log.FlagsFromBits(log.Llevelinitial)})
			w.OutputWriteCloser = util.NopCloser{Writer: out}
			return w
		}
		mainWriter := writer("app", log.ERROR, app)
		stop := log.StartDefault(mainWriter)
		defer stop()
		unblock := sync.OnceFunc(func() { close(release) })
		defer unblock()
		logs := startHTTPLoggers(setting.LogConfig{})
		if logs.security == nil || logs.security.GetLevel() != log.WARN || logs.router != nil || logs.access != nil {
			t.Fatal("missing independent security logger")
		}
		securityWriter := writer("security", log.WARN, security)
		logs.security.ReplaceAllWriters(securityWriter)
		a := &authService{store: rejectedStore{}, frontendURL: "http://localhost", cookieOnly: true, timeout: time.Second}
		cfg := config{Environment: "local"}
		handler := ingress(cfg, logs, newRouter(a, http.NotFound))
		var want strings.Builder
		for _, code := range []int{401, 403, 429} {
			req := settingsWriteRequest(t, a.frontendURL)
			route := "unmatched"
			switch code {
			case 401:
				req.Header.Del("Cookie")
			case 403:
				req.Header.Set("Origin", "https://private.invalid")
			case 429:
				req.Method, req.URL.Path = http.MethodPost, "/api/v1/auth/reauth"
				req.Header.Set("Origin", a.frontendURL)
				req.Body = io.NopCloser(strings.NewReader(`{"purpose":"change_password","currentPassword":"PRIVATE"}`))
				route = "POST /api/v1/auth/reauth"
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			id := w.Header().Get("X-Request-ID")
			if w.Code != code || len(id) != 32 || (code == 429 && w.Header().Get("Retry-After") != "900") {
				t.Fatalf("unexpected rejection for %d: %d", code, w.Code)
			}
			fmt.Fprintf(&want, "[W] security event=request_rejected request_id=%s route=%q status=%d\n", id, route, code)
		}
		// An ordinary 404 must not become a rejection or expose a raw path.
		missing := httptest.NewRequest(http.MethodGet, "/PRIVATE?token=PRIVATE", nil)
		handler.ServeHTTP(httptest.NewRecorder(), missing)

		var panicID string
		for _, value := range []any{privatePanic{}, http.ErrAbortHandler} {
			w := httptest.NewRecorder()
			func() {
				defer func() {
					if recover() != http.ErrAbortHandler {
						t.Fatal("must abort without exposing the panic")
					}
				}()
				ingress(cfg, logs, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(value) })).ServeHTTP(w, settingsWriteRequest(t, a.frontendURL))
			}()
			if value != http.ErrAbortHandler {
				panicID = w.Header().Get("X-Request-ID")
			}
		}
		synctest.Wait()
		if securityWriter.DrainStatus().InFlight != log.WARN || mainWriter.DrainStatus().InFlight != log.ERROR {
			t.Fatal("expected two independently blocked writers")
		}
		unblock()
		if !stop() || legacy.Len() != 0 || security.buf.String() != want.String() {
			t.Fatal("missing, duplicate or unsafe security output")
		}
		if len(panicID) != 32 || app.buf.String() != "[E] http request_id="+panicID+" handler_panic_type=main.privatePanic\n" {
			t.Fatal("unexpected application diagnostic")
		}
	})
}
