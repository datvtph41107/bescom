package cmd

import (
	"context"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
)

func installSignals() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
}

// stopLimit leaves room for the HTTP server to drain and the pool to close.
const stopLimit = 10 * time.Second

// limitStop calls late when the process is still running stopLimit after ctx is
// done. Go cannot end a goroutine from outside, so ending the process is the only
// limit that holds for every kind of code.
func limitStop(ctx context.Context, finished <-chan struct{}, late func()) {
	<-ctx.Done()
	select {
	case <-finished:
	case <-time.After(stopLimit):
		late()
	}
}

// exitLate shows where each goroutine is, which names the line that did not stop.
// PostgreSQL rolls back transactions whose connection ends.
func exitLate() {
	stacks := make([]byte, 1<<20)
	stacks = stacks[:runtime.Stack(stacks, true)]
	log.Error("Still stopping after %s, exiting now\n%s", stopLimit, stacks)
	os.Exit(1)
}
