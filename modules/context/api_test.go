package context_test

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/context"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
)

func TestAPIErrorPublishesOnlyClientErrors(t *testing.T) {
	var app bytes.Buffer
	logger := log.GetLogger(log.DEFAULT)
	logger.ReplaceAllWriters(log.EventWriter{Mode: log.WriterMode{Level: log.INFO}, Output: &app})
	t.Cleanup(func() { logger.ReplaceAllWriters() })
	for status, want := range map[int]string{
		http.StatusBadRequest:          "detail",
		http.StatusInternalServerError: "Internal Server Error",
		http.StatusServiceUnavailable:  "Service Unavailable",
	} {
		app.Reset()
		rec := httptest.NewRecorder()
		ctx := context.APIContext{Base: context.NewBaseContext(rec, httptest.NewRequest(http.MethodGet, "/", nil))}
		ctx.APIError(status, "detail")
		if body := strings.TrimSpace(rec.Body.String()); rec.Code != status || body != `{"message":"`+want+`"}` {
			t.Errorf("%d: status=%d body=%s", status, rec.Code, body)
		}
		if logged := strings.Contains(app.String(), "APIError: detail"); logged != (status >= 500) {
			t.Errorf("%d: logged=%v", status, logged)
		}
	}
}

func TestAPIErrorAuto(t *testing.T) {
	var app bytes.Buffer
	logger := log.GetLogger(log.DEFAULT)
	logger.ReplaceAllWriters(log.EventWriter{Mode: log.WriterMode{Level: log.INFO}, Output: &app})
	t.Cleanup(func() { logger.ReplaceAllWriters() })
	for _, tc := range []struct {
		err    error
		status int
		logged bool
	}{
		{fmt.Errorf("load profile: %w", util.ErrNotExist), http.StatusNotFound, false},
		{errors.New("connection refused"), http.StatusInternalServerError, true},
	} {
		app.Reset()
		rec := httptest.NewRecorder()
		ctx := context.APIContext{Base: context.NewBaseContext(rec, httptest.NewRequest(http.MethodGet, "/", nil))}
		ctx.APIErrorAuto(tc.err)
		if rec.Code != tc.status || strings.Contains(rec.Body.String(), tc.err.Error()) {
			t.Errorf("%v: status=%d body=%s", tc.err, rec.Code, rec.Body)
		}
		if logged := strings.Contains(app.String(), "api_test.go"); logged != tc.logged {
			t.Errorf("%v: log %q", tc.err, app.String())
		}
	}
}
