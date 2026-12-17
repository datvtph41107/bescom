package common

import (
	"bytes"
	"errors"
	"io"
	stdlog "log"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/textproto"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/modules/util"
	"github.com/datvtph41107/bescom/services/context"
)

// A recorder cannot distinguish bytes accepted by Write from bytes received
// by the client. Use a fresh HTTP/1.1 connection and a real body reader.
// The process default logger is shared, so these cases must run serially.
func TestRecoveryHTTP1(t *testing.T) {
	const failure = "Internal Server Error\n"
	const (
		abortCase = "explicit abort"
		hintsCase = "early hints"
	)
	for _, tc := range []struct {
		name      string
		prepare   func(*testing.T, context.ResponseWriter)
		status    int // Zero means no final response reached the client.
		body      string
		truncated bool
	}{
		{"before write", nil, 500, failure, false},
		{"buffered header", func(_ *testing.T, w context.ResponseWriter) { w.WriteHeader(200) }, 0, "", false},
		{"buffered body", func(_ *testing.T, w context.ResponseWriter) { _, _ = w.Write([]byte("partial")) }, 0, "", false},
		{"flush only", func(_ *testing.T, w context.ResponseWriter) { w.Flush() }, 200, "", true},
		{"flushed body", func(_ *testing.T, w context.ResponseWriter) {
			_, _ = w.Write([]byte("partial"))
			w.Flush()
		}, 200, "partial", true},
		{"complete body", func(_ *testing.T, w context.ResponseWriter) {
			w.Header().Set("Content-Length", "7")
			_, _ = w.Write([]byte("partial"))
			w.Flush()
		}, 200, "partial", false},
		{abortCase, func(_ *testing.T, w context.ResponseWriter) { panic(http.ErrAbortHandler) }, 0, "", false},
		{hintsCase, func(_ *testing.T, w context.ResponseWriter) { w.WriteHeader(http.StatusEarlyHints) }, 500, failure, false},
		{"write error", func(t *testing.T, w context.ResponseWriter) {
			w.Header().Set("Content-Length", "1")
			_, err := w.Write([]byte("exceeds declared length"))
			if !errors.Is(err, http.ErrContentLength) || w.WrittenSize() != 0 || w.WrittenStatus() != 200 {
				t.Errorf("write error=%v size=%d status=%d", err, w.WrittenSize(), w.WrittenStatus())
			}
		}, 0, "", false},
		{"before hook panic", func(_ *testing.T, w context.ResponseWriter) {
			w.Before(func(context.ResponseWriter) { panic("private-hook") })
			w.WriteHeader(200)
		}, 500, failure, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output, diagnostics bytes.Buffer
			writer := log.NewEventWriterBase("recovery", "memory", log.WriterMode{Level: log.ERROR})
			writer.OutputWriteCloser = util.NopCloser{Writer: &output}
			stop := log.StartDefault(writer)
			defer stop()
			var cleanups, hints atomic.Int32
			handler := RequestContextHandler()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reqctx.FromContext(r.Context()).AddCleanUp(func() { cleanups.Add(1) })
				if tc.prepare != nil {
					tc.prepare(t, w.(context.ResponseWriter))
				}
				panic("private-panic")
			}))
			srv := httptest.NewUnstartedServer(handler)
			srv.Config.ErrorLog = stdlog.New(&diagnostics, "", 0)
			srv.Start()
			defer srv.Close()
			client := srv.Client()
			client.Timeout = 3 * time.Second
			req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			trace := &httptrace.ClientTrace{Got1xxResponse: func(code int, _ textproto.MIMEHeader) error {
				if code == http.StatusEarlyHints {
					hints.Add(1)
				}
				return nil
			}}
			resp, doErr := client.Do(req.WithContext(httptrace.WithClientTrace(req.Context(), trace)))
			var status int
			var body []byte
			var readErr error
			if resp != nil {
				status = resp.StatusCode
				body, readErr = io.ReadAll(resp.Body)
				resp.Body.Close()
			}
			srv.Close()
			if !stop() {
				t.Fatal("log drain timed out")
			}
			if tc.status == 0 {
				if resp != nil || !errors.Is(doErr, io.EOF) {
					t.Errorf("expected abort before headers, status=%d err=%v", status, doErr)
				}
			} else if doErr != nil || status != tc.status || string(body) != tc.body {
				t.Errorf("status=%d body=%q err=%v", status, body, doErr)
			}
			if (tc.truncated && !errors.Is(readErr, io.ErrUnexpectedEOF)) || (!tc.truncated && readErr != nil) {
				t.Errorf("unexpected body result: %v", readErr)
			}
			if tc.name == hintsCase && hints.Load() != 1 {
				t.Error("missing 103")
			}
			if cleanups.Load() != 1 {
				t.Errorf("cleanup calls=%d", cleanups.Load())
			}
			if diagnostics.Len() != 0 {
				t.Error("unexpected net/http diagnostic or second panic")
			}
			count := strings.Count(output.String(), "[E] request panic")
			if tc.name == abortCase {
				if output.Len() != 0 {
					t.Error("explicit abort logged as panic")
				}
			} else if count != 1 || strings.Contains(output.String(), "private-") {
				t.Error("expected one sanitized panic log")
			}
			t.Logf("status=%d body=%q requestErr=%v readErr=%v errors=%d", status, body, doErr, readErr, count)
		})
	}
}
