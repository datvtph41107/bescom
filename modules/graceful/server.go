package graceful

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

const shutdownTimeout = readHeaderTimeout + time.Second

func serve(
	ctx context.Context,
	server *http.Server,
	ln net.Listener,
) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	shutdownDone := make(chan error)

	go func() {
		<-ctx.Done()
		shutdownDone <- shutdown(server)
	}()

	serveErr := server.Serve(ln)

	cancel()
	shutdownErr := <-shutdownDone

	if serveErr == http.ErrServerClosed {
		return shutdownErr
	}

	return errors.Join(serveErr, shutdownErr)
}

func shutdown(server *http.Server) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		shutdownTimeout,
	)
	defer cancel()

	err := server.Shutdown(ctx)

	if errors.Is(err, context.DeadlineExceeded) {
		return errors.Join(
			fmt.Errorf(
				"HTTP shutdown exceeded %s: %w",
				shutdownTimeout,
				err,
			),
			server.Close(),
		)
	}

	return err
}
