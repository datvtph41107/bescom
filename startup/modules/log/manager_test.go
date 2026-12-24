package log

import (
	"sync"
	"testing"
)

func TestManagerRouter(t *testing.T) {
	m := NewManager()
	defer m.Close()
	router := m.GetLogger("router")
	if router == nil || router.GetLevel() != NONE {
		t.Fatal("new router logger should be unconfigured")
	}
	w, output := target("console.router", INFO)
	router.ReplaceAllWriters(w)
	consumer := m.GetLogger("router")
	if consumer != router || consumer == m.GetLogger(DEFAULT) {
		t.Fatal("incorrect logger identity")
	}
	consumer.Log(0, &Event{Level: DEBUG}, "filtered")
	consumer.Log(0, &Event{Level: INFO, Caller: "HTTPRequest"}, "router: completed GET /api/v1/me/workspaces/{id}/settings, 200 OK")
	m.Close()
	await(t, w.stopped)
	if got := output.String(); got != "[I] router: completed GET /api/v1/me/workspaces/{id}/settings, 200 OK\n" {
		t.Fatalf("unexpected output %q", got)
	} else {
		t.Log(got)
	}
	if router.DrainTimeouts() != 0 || m.ctx.Err() == nil {
		t.Fatal("shutdown failed")
	}
}

func TestManagerConcurrentLookup(t *testing.T) {
	m := NewManager()
	defer m.Close()
	for _, name := range []string{"router", DEFAULT} {
		var results [64]*LoggerImpl
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := range results {
			wg.Go(func() { <-start; results[i] = m.GetLogger(name) })
		}
		close(start)
		wg.Wait()
		for _, logger := range results {
			if logger == nil || logger != results[0] {
				t.Fatalf("multiple or nil instances for %s", name)
			}
		}
	}
	if len(m.loggers) != 2 || m.defaultLogger.Load() != m.loggers[DEFAULT] {
		t.Fatal("wrong cache or map")
	}
}

func TestManagerConcurrentClose(t *testing.T) {
	m := NewManager()
	m.GetLogger(DEFAULT)
	m.GetLogger("router")
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 16 {
		wg.Go(func() { <-start; m.Close() })
		wg.Go(func() { <-start; m.GetLogger(DEFAULT); m.GetLogger("access") })
	}
	close(start)
	wg.Wait()
	for _, name := range []string{DEFAULT, "router", "access", "new"} {
		if m.GetLogger(name) != nil {
			t.Fatalf("logger %s returned after shutdown", name)
		}
	}
}
