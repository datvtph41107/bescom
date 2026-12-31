package graceful

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// readTimeout covers the headers and the body, so a client that stops sending
// cannot hold a handler.
const readTimeout = 5 * time.Second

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
		Handler:     handler,
		ReadTimeout: readTimeout,
		IdleTimeout: time.Minute,
	}

	return serve(ctx, server, ln)
}
