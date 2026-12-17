package common

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
)

func TestRecoveryUsesOperationalLogger(t *testing.T) {
	var output bytes.Buffer
	writer := log.NewEventWriterBase("recovery", "memory", log.WriterMode{Level: log.ERROR})
	writer.OutputWriteCloser = util.NopCloser{Writer: &output}
	stop := log.StartDefault(writer)
	defer stop()

	handler := RequestContextHandler()(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("private-panic-value")
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/private-path?key=private-query", nil))
	stop()
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != "Internal Server Error\n" {
		t.Fatalf("response %d %q", rec.Code, rec.Body.String())
	}
	got := output.String()
	if strings.Count(got, "[E] request panic") != 1 || !strings.Contains(got, "recovery.go:") || !strings.Contains(got, `method="GET" type=string`) || strings.Contains(got, "private-") {
		t.Fatal("expected a single recovery error with caller and no panic value or request target")
	}
}
