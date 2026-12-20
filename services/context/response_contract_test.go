package context

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type partialWriter struct{ http.ResponseWriter }

func (partialWriter) Write([]byte) (int, error) { return 2, io.ErrShortWrite }

func TestResponseContract(t *testing.T) {
	raw := partialWriter{httptest.NewRecorder()}
	w := WrapResponseWriter(raw)
	if w.Unwrap() != raw || WrapResponseWriter(w) != w || w.WrittenStatus() != 0 {
		t.Fatal("identity or initial status")
	}
	if err := http.NewResponseController(w).Flush(); !errors.Is(err, http.ErrNotSupported) || w.WrittenStatus() != 0 || w.WriteFailed() {
		t.Fatal("unsupported flush", err)
	}
	n, err := w.Write([]byte("abcd"))
	if n != 2 || err != io.ErrShortWrite || !w.WriteFailed() || w.WrittenSize() != 2 || w.WrittenStatus() != 200 {
		t.Fatal(n, err, w)
	}
	w = WrapResponseWriter(httptest.NewRecorder())
	w.WriteHeader(http.StatusSwitchingProtocols)
	w.WriteHeader(204)
	if w.WrittenStatus() != 101 {
		t.Fatal(w.WrittenStatus())
	}
}

func TestResponseInvalidStatus(t *testing.T) {
	w := WrapResponseWriter(httptest.NewRecorder())
	defer func() {
		if recover() == nil || w.WrittenStatus() != 0 {
			t.Fatal("invalid status must not be recorded")
		}
	}()
	w.WriteHeader(99)
}

type shortWriter struct{ http.ResponseWriter }

func (shortWriter) Write([]byte) (int, error) { return 1, nil }

type flushFailure struct{ http.ResponseWriter }

func (flushFailure) FlushError() error { return io.ErrClosedPipe }

func TestResponseWriteFailure(t *testing.T) {
	w := WrapResponseWriter(shortWriter{httptest.NewRecorder()})
	if n, err := w.Write([]byte("abc")); n != 1 || err != io.ErrShortWrite || !w.WriteFailed() {
		t.Fatal(n, err, w)
	}
	if n, err := w.Write([]byte("d")); n != 1 || err != nil || !w.WriteFailed() || w.WrittenSize() != 2 {
		t.Fatal("a later success must not erase a failure", n, err, w)
	}
	w = WrapResponseWriter(flushFailure{httptest.NewRecorder()})
	w.WriteHeader(http.StatusNotFound)
	if err := http.NewResponseController(w).Flush(); err != io.ErrClosedPipe || !w.WriteFailed() || w.WrittenStatus() != 404 {
		t.Fatal("failed flush", err, w)
	}
}
