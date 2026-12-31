package graceful

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

// pipeListener keeps all I/O in memory so synctest can control the clock.
type pipeListener struct {
	conns  chan net.Conn
	closed chan struct{}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error   { close(l.closed); return nil }
func (l *pipeListener) Addr() net.Addr { return &net.TCPAddr{} }

func TestShutdownDrainsActiveRequest(t *testing.T) {
	for _, tc := range []struct {
		name     string
		work     time.Duration
		limit    time.Duration
		timedOut bool
	}{
		// Shutdown polls for idle connections, so completion is not instant.
		{"request finishes", time.Second, 2 * time.Second, false},
		{"deadline closes the connection", time.Minute, shutdownTimeout, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				client, server := net.Pipe()
				defer client.Close()
				ln := &pipeListener{conns: make(chan net.Conn, 1), closed: make(chan struct{})}
				ln.conns <- server
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				served := make(chan error, 1)
				go func() {
					served <- ServeHTTP(ctx, ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						select {
						case <-time.After(tc.work):
							_, _ = io.WriteString(w, "done")
						case <-r.Context().Done():
						}
					}))
				}()
				if _, err := io.WriteString(client, "GET / HTTP/1.1\r\nHost: bescom\r\n\r\n"); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()

				start := time.Now()
				stop()
				resp, respErr := http.ReadResponse(bufio.NewReader(client), nil)
				if respErr == nil {
					body, err := io.ReadAll(resp.Body)
					if err != nil || string(body) != "done" {
						t.Errorf("body=%q err=%v", body, err)
					}
				}
				err := <-served
				if (respErr != nil) != tc.timedOut || (err != nil) != tc.timedOut || errors.Is(err, context.DeadlineExceeded) != tc.timedOut {
					t.Errorf("response error=%v, serve error=%v", respErr, err)
				}
				if got := time.Since(start); got > tc.limit {
					t.Errorf("returned after %v, want at most %v", got, tc.limit)
				}
			})
		})
	}
}

type brokenListener struct{ net.Listener }

func (brokenListener) Accept() (net.Conn, error) { return nil, net.ErrClosed }
func (brokenListener) Close() error              { return nil }
func (brokenListener) Addr() net.Addr            { return &net.TCPAddr{} }

func TestServeReportsAcceptFailure(t *testing.T) {
	if err := ServeHTTP(t.Context(), brokenListener{}, http.NotFoundHandler()); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("accept failure: %v", err)
	}
}

// The server keeps running here: no shutdown frees the handler.
func TestUnfinishedBodyReleasesHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		ln := &pipeListener{conns: make(chan net.Conn, 1), closed: make(chan struct{})}
		ln.conns <- server
		ctx, stop := context.WithCancel(t.Context())
		start, released, served := time.Now(), make(chan time.Duration, 1), make(chan error, 1)
		go func() {
			served <- ServeHTTP(ctx, ln, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				if _, err := io.ReadAll(r.Body); err != nil {
					released <- time.Since(start)
				}
			}))
		}()
		if _, err := io.WriteString(client, "POST / HTTP/1.1\r\nHost: bescom\r\nContent-Length: 100\r\n\r\nabc"); err != nil {
			t.Fatal(err)
		}
		if got := <-released; got != readTimeout {
			t.Errorf("handler released after %v, want %v", got, readTimeout)
		}
		go func() { _, _ = io.Copy(io.Discard, client) }()
		stop()
		if err := <-served; err != nil {
			t.Error(err)
		}
	})
}
