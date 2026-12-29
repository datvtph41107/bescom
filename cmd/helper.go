package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func installSignals() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
}
