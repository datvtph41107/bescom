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
	if err := http.NewResponseController(w).Flush(); !errors.Is(err, http.ErrNotSupported) || w.WrittenStatus() != 0 {
		t.Fatal("unsupported flush", err)
	}
	n, err := w.Write([]byte("abcd"))
	if n != 2 || err != io.ErrShortWrite || w.WrittenSize() != 2 || w.WrittenStatus() != 200 {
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
