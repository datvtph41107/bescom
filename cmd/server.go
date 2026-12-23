package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
)

func newHTTPServer(addr string, handler http.Handler, cfg setting.WebConfig) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      cfg.WriteTimeout,
	}
}

// listen returns an open socket. The caller must close it or hand it to Serve.
func listen(ctx context.Context, addr string) (net.Listener, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen HTTP: %w", err)
	}
	log.Info("Listen: http://%s", listener.Addr())
	return listener, nil
}

// Serve owns the listener. Cancellation requests a bounded graceful shutdown.
func serveHTTP(ctx context.Context, server *http.Server, listener net.Listener, timeout time.Duration) error {
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		return fmt.Errorf("serve HTTP: %w", errors.Join(err, server.Close()))
	case <-ctx.Done():
	}
	log.Info("Shutdown requested, draining HTTP requests")
	drain, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	err := server.Shutdown(drain)
	if err != nil {
		err = fmt.Errorf("shutdown HTTP: %w", errors.Join(err, server.Close()))
	}
	if serveErr := <-done; !errors.Is(serveErr, http.ErrServerClosed) {
		return errors.Join(err, fmt.Errorf("serve HTTP: %w", serveErr))
	}
	if err != nil {
		return err
	}
	log.Info("HTTP server stopped gracefully")
	return nil
}
