package log

import "testing"

func TestGlobalManagerRouting(t *testing.T) {
	if GetLogger(DEFAULT) != &bootstrapLogger || GetLogger("router") != &bootstrapLogger {
		t.Fatal("expected bootstrap before startup")
	}
	w, app := target("console", INFO)
	stop := StartDefault(w)
	defer stop()

	m := operational.Load()
	router := GetLogger("router")
	if router == GetLogger(DEFAULT) || router != GetLogger("router") || router.GetLevel() != NONE || GetLogger(DEFAULT) != m.GetLogger(DEFAULT) {
		t.Fatal("wrong logger or initial level")
	}
	rw, routes := target("console", INFO)
	router.ReplaceAllWriters(rw)
	Info("ready")
	router.Log(0, &Event{Level: INFO}, "GET /settings 200")
	if !stop() || m.GetLogger("router") != nil || GetLogger("router") != &bootstrapLogger || GetLogger(DEFAULT) != &bootstrapLogger {
		t.Fatal("shutdown did not restore bootstrap")
	}
	t.Logf("default=%q router=%q", app.String(), routes.String())
	if app.String() != "[I] ready\n" || routes.String() != "[I] GET /settings 200\n" {
		t.Fatal("wrong routing")
	}
}

func TestGlobalManagerNamedTimeout(t *testing.T) {
	w, _ := target("console", INFO)
	stop := StartDefault(w)
	defer stop()
	rw, _ := target("slow", INFO)
	sink := &slowSink{entered: make(chan struct{}), release: make(chan struct{})}
	rw.OutputWriteCloser = sink
	defer func() { close(sink.release); await(t, rw.stopped) }()
	router := GetLogger("router")
	router.ReplaceAllWriters(rw)
	router.Log(0, &Event{Level: INFO}, "blocked")
	await(t, sink.entered)
	if stop() || stop() || operational.Load() != nil {
		t.Fatal("lost router timeout")
	}
}

func TestGlobalManagerOwnedWriter(t *testing.T) {
	w, out := target("console", INFO)
	stop := StartDefault(w)
	defer stop()
	mustPanic(t, func() { StartDefault(w) })
	Info("retained")
	if !stop() || out.String() != "[I] retained\n" {
		t.Fatal("active logger affected")
	}
}
