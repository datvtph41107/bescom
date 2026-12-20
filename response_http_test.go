package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/textproto"
	"testing"

	appctx "github.com/datvtph41107/bescom/services/context"
)

func TestUnifiedHTTP(t *testing.T) {
	type state struct{ status, size int }
	seen := make(chan state, 1)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw, ok := w.(*appctx.Response)
		if !ok {
			t.Error("missing shared writer")
			return
		}
		if appctx.WrapResponseWriter(w) != rw {
			t.Error("duplicate writer")
		}
		defer func() { seen <- state{rw.WrittenStatus(), rw.WrittenSize()} }()
		switch r.URL.Path {
		case "/health":
			healthHandler(w, r)
		case "/chunks":
			_, _ = io.WriteString(w, "abc")
			_, _ = io.WriteString(w, "đ")
		case "/empty":
			return
		case "/early":
			w.WriteHeader(103)
			if rw.WrittenStatus() != 0 {
				t.Error("103 treated as final")
			}
			w.WriteHeader(204)
		case "/first":
			w.WriteHeader(201)
			w.WriteHeader(404)
		case "/flush":
			if err := http.NewResponseController(w).Flush(); err != nil {
				t.Error(err)
			}
			w.WriteHeader(409)
		case "/nobody":
			w.WriteHeader(204)
			if n, err := w.Write([]byte("x")); n != 0 || err != http.ErrBodyNotAllowed {
				t.Error(n, err)
			}
		}
	})
	srv := httptest.NewServer(ingress(config{Environment: "local"}, httpLoggers{}, handler))
	defer srv.Close()
	for _, tc := range []struct {
		method, path               string
		status, size, client, body int
	}{
		{"GET", "/health", 200, 16, 200, 16},
		{"HEAD", "/health", 200, 16, 200, 0},
		{"GET", "/chunks", 200, 5, 200, 5},
		{"GET", "/empty", 0, 0, 200, 0},
		{"GET", "/early", 204, 0, 204, 0},
		{"GET", "/first", 201, 0, 201, 0},
		{"GET", "/flush", 200, 0, 200, 0},
		{"GET", "/nobody", 204, 0, 204, 0},
	} {
		req, err := http.NewRequest(tc.method, srv.URL+tc.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		interim := make(chan int, 1)
		trace := &httptrace.ClientTrace{Got1xxResponse: func(code int, h textproto.MIMEHeader) error { interim <- code; return nil }}
		resp, err := srv.Client().Do(req.WithContext(httptrace.WithClientTrace(req.Context(), trace)))
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if tc.path == "/early" && (len(interim) != 1 || <-interim != 103) {
			t.Fatal("missing 103")
		}
		select {
		case got := <-seen:
			t.Logf("%s %s wrapper=%d/%d client=%d/%d", tc.method, tc.path, got.status, got.size, resp.StatusCode, len(body))
			if got.status != tc.status || got.size != tc.size || resp.StatusCode != tc.client || len(body) != tc.body {
				t.Fatal(tc)
			}
		default:
			t.Fatal("missing writer observation")
		}
	}
}
