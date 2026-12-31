package cmd

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestLimitStop(t *testing.T) {
	for _, tc := range []struct {
		name string
		work time.Duration // After the signal.
		late bool
	}{
		{"stops in time", stopLimit - time.Second, false},
		{"does not stop", time.Hour, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, signal := context.WithCancel(t.Context())
				finished := make(chan struct{})
				var lateAfter time.Duration
				start := time.Now()
				go limitStop(ctx, finished, func() { lateAfter = time.Since(start) })

				time.Sleep(time.Hour) // The limit starts at the signal, not at startup.
				start = time.Now()
				signal()
				time.Sleep(tc.work)
				close(finished)
				synctest.Wait()
				if want := map[bool]time.Duration{true: stopLimit}[tc.late]; lateAfter != want {
					t.Fatalf("late after %v, want %v", lateAfter, want)
				}
			})
		})
	}
}
