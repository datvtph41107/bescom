package log_test

import (
	"bytes"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
)

func TestGlobalManager(t *testing.T) {
	t.Cleanup(func() { _ = log.GetManager().Close() })
	var out bytes.Buffer
	m := log.GetManager()
	w := log.EventWriter{Name: "shared", Mode: log.WriterMode{Level: log.WARN}, Output: &out}
	m.GetLogger(log.DEFAULT).ReplaceAllWriters(w)
	m.GetLogger("router").ReplaceAllWriters(w)
	if log.GetManager() != m || log.GetLogger(log.DEFAULT) != m.GetLogger(log.DEFAULT) ||
		log.GetLogger("router") != m.GetLogger("router") || log.GetLevel() != log.WARN {
		t.Fatal("global API does not use the installed manager")
	}
	log.Info("filtered")
	log.GetLogger("access").Error("disabled")
	_, _, line, _ := runtime.Caller(0)
	log.Warn("global %d", 1)
	log.GetLogger(log.DEFAULT).Warn("default")
	log.GetLogger("router").Error("router")
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	want := []string{"[W] global 1", "[W] default", "[E] router"}
	if len(lines) != len(want) {
		t.Fatalf("unexpected output: %q", out.String())
	}
	for i, msg := range want {
		suffix := fmt.Sprintf(" modules/log/logger_global_test.go:%d:TestGlobalManager() %s", line+i+1, msg)
		if !strings.HasSuffix(lines[i], suffix) {
			t.Errorf("got %q, want suffix %q", lines[i], suffix)
		}
	}
}
