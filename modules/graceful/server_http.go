package graceful

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

const readHeaderTimeout = 5 * time.Second

func ServeHTTP(
	ctx context.Context,
	ln net.Listener,
	handler http.Handler,
) error {
	if handler == nil {
		return errors.Join(
			errors.New("serve HTTP: missing handler"),
			ln.Close(),
		)
	}

	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       time.Minute,
	}

	return serve(ctx, server, ln)
}
