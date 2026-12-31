package context_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/context"
	"github.com/datvtph41107/bescom/modules/log"
)

type failingWriter struct {
	*httptest.ResponseRecorder
	writes int
}

func (w *failingWriter) Write(p []byte) (int, error) {
	w.writes++
	n, _ := w.ResponseRecorder.Write(p[:min(2, len(p))])
	return n, io.ErrClosedPipe
}

func TestJSONWriteFailure(t *testing.T) {
	var diagnostic bytes.Buffer
	logger := log.GetLogger(log.DEFAULT)
	logger.ReplaceAllWriters(log.EventWriter{Mode: log.WriterMode{Level: log.ERROR}, Output: &diagnostic})
	t.Cleanup(func() { logger.ReplaceAllWriters() })

	w := &failingWriter{ResponseRecorder: httptest.NewRecorder()}
	b := context.NewBaseContext(w, httptest.NewRequest(http.MethodGet, "/", nil))
	b.JSON(http.StatusCreated, map[string]int{"id": 1})
	if w.Code != 201 || b.Resp.WrittenStatus() != 201 || b.Resp.WrittenSize() != 2 || w.writes != 1 {
		t.Fatalf("status=%d recorded=%d bytes=%d writes=%d", w.Code, b.Resp.WrittenStatus(), b.Resp.WrittenSize(), w.writes)
	}
	if !strings.Contains(diagnostic.String(), "Render JSON failed: "+io.ErrClosedPipe.Error()) {
		t.Fatal(diagnostic.String())
	}
}

type headerWriter struct {
	http.ResponseWriter
	codes []int
}

func (w *headerWriter) WriteHeader(code int) {
	w.codes = append(w.codes, code)
}

func TestFinalStatus(t *testing.T) {
	w := new(headerWriter)
	resp := context.WrapResponseWriter(w)
	resp.WriteHeader(http.StatusEarlyHints)
	if resp.WrittenStatus() != 0 {
		t.Fatal("103 committed a final status")
	}
	resp.WriteHeader(http.StatusNoContent)
	resp.WriteHeader(http.StatusInternalServerError)
	if resp.WrittenStatus() != 204 || len(w.codes) != 2 || w.codes[0] != 103 || w.codes[1] != 204 {
		t.Fatalf("status=%d headers=%v", resp.WrittenStatus(), w.codes)
	}
}
