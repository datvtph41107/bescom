package context

import (
	"net/http"
	"slices"
	"testing"
)

// ResponseRecorder stops at the first header, including 1xx. Record calls
// directly to distinguish the informational headers from the final status.
type headerHistory struct {
	http.ResponseWriter
	codes []int
}

func (h *headerHistory) WriteHeader(status int) { h.codes = append(h.codes, status) }

func TestResponseFinalStatus(t *testing.T) {
	h := new(headerHistory)
	w := WrapResponseWriter(h)
	w.WriteHeader(http.StatusProcessing)
	w.WriteHeader(http.StatusEarlyHints)
	if w.WrittenStatus() != 0 {
		t.Fatal("informational response finalized the request")
	}
	w.WriteHeader(http.StatusCreated)
	w.WriteHeader(http.StatusInternalServerError)
	if w.WrittenStatus() != 201 || !slices.Equal(h.codes, []int{102, 103, 201}) {
		t.Fatalf("status=%d headers=%v", w.WrittenStatus(), h.codes)
	}
}

func TestResponseSwitchingProtocols(t *testing.T) {
	h := new(headerHistory)
	w := WrapResponseWriter(h)
	w.WriteHeader(http.StatusSwitchingProtocols)
	w.WriteHeader(http.StatusInternalServerError)
	if w.WrittenStatus() != 101 || !slices.Equal(h.codes, []int{101}) {
		t.Fatalf("status=%d headers=%v", w.WrittenStatus(), h.codes)
	}
}

func TestBeforeHookCanWriteHeaderOnce(t *testing.T) {
	h := new(headerHistory)
	w := WrapResponseWriter(h)
	calls := 0
	w.Before(func(r ResponseWriter) {
		calls++
		if calls > 1 {
			t.Fatal("Before hook re-entered")
		}
		r.WriteHeader(http.StatusForbidden)
	})
	w.WriteHeader(http.StatusOK)
	if calls != 1 || w.WrittenStatus() != 403 || !slices.Equal(h.codes, []int{403}) {
		t.Fatalf("calls=%d status=%d headers=%v", calls, w.WrittenStatus(), h.codes)
	}
}
