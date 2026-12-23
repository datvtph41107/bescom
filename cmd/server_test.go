package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"testing"
	"time"
)

// The kernel chooses the test port. The application still requires 1..65535.
func TestListenConflictAndRebind(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	listener, err := listen(ctx, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	addr := listener.Addr().String()
	cancel() // A successful Listen does not track this context anymore.
	other, err := listen(t.Context(), addr)
	if other != nil {
		other.Close()
		t.Fatal("second listener bound to same endpoint")
	}
	if !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("expected EADDRINUSE: %v", err)
	}
	t.Log(err)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := listen(t.Context(), addr)
	if err != nil {
		t.Fatal(err)
	}
	again.Close()
}

func TestServeHTTPShutdown(t *testing.T) {
	for _, tc := range []struct {
		name    string
		timeout time.Duration
		force   bool
	}{
		{"drain", 3 * time.Second, false}, {"deadline", 100 * time.Millisecond, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			l, err := listen(ctx, "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			addr := l.Addr().String()
			started := make(chan struct{})
			release := make(chan struct{})
			finished := make(chan struct{})
			shutdown := make(chan struct{})
			server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer close(finished)
				close(started)
				select {
				case <-release:
					w.WriteHeader(http.StatusNoContent)
				case <-r.Context().Done():
				}
			})}
			server.RegisterOnShutdown(func() { close(shutdown) })
			defer server.Close()
			done := make(chan error, 1)
			go func() { done <- serveHTTP(ctx, server, l, tc.timeout) }()
			response := make(chan error, 1)
			go func() {
				client := http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
				res, err := client.Get("http://" + addr)
				if err == nil {
					res.Body.Close()
					if res.StatusCode != http.StatusNoContent {
						err = fmt.Errorf("status %d", res.StatusCode)
					}
				}
				response <- err
			}()
			wait := func(ch <-chan struct{}, name string) {
				t.Helper()
				select {
				case <-ch:
				case <-time.After(5 * time.Second):
					t.Fatal("timeout", name)
				}
			}
			wait(started, "start handler")
			cancel()
			wait(shutdown, "Shutdown called")
			if !tc.force {
				select {
				case err := <-done:
					t.Fatalf("returned before handler completed: %v", err)
				default:
				}
				close(release)
			}
			select {
			case err := <-done:
				if tc.force && !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("expected deadline: %v", err)
				}
				if !tc.force && err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("shutdown blocked")
			}
			wait(finished, "finish handler")
			if err := <-response; !tc.force && err != nil {
				t.Fatal(err)
			}
			again, err := net.Listen("tcp", addr)
			if err != nil {
				t.Fatal(err)
			}
			again.Close()
		})
	}
}
