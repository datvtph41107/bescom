package setting

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
)

func TestInitManagedLoggers(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg := parseLog(t, `[log]
LEVEL = Info
logger.router.MODE = debug-file
logger.database.MODE = database-file,debug-file
[log.debug-file]
TYPE = file
FILE_NAME = debug.log
LEVEL = Debug
[log.database-file]
TYPE = file
FILE_NAME = database.log
[log.unused]
TYPE = file
FILE_NAME = unused.log`)
	if _, err := os.Stat("debug.log"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("parsing opened a file: %v", err)
	}
	m := log.NewManager()
	err := initManagedLoggers(m, cfg)
	if err != nil {
		_ = m.Close()
		t.Fatal(err)
	}
	m.GetLogger("router").Log(0, log.Event{Level: log.DEBUG}, "router-debug")
	m.GetLogger("database").Log(0, log.Event{Level: log.DEBUG}, "database-debug")
	m.GetLogger("database").Log(0, log.Event{Level: log.INFO}, "database-info")
	m.GetLogger("access").Log(0, log.Event{Level: log.INFO}, "access-off")
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	assertEvents(t, "debug.log", "router-debug", "database-debug", "database-info")
	assertEvents(t, "database.log", "database-info")
	if _, err := os.Stat("unused.log"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unused writer: %v", err)
	}
}

func TestInitManagedLoggersPartialFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	cfg := parseLog(t, `[log]
MODE = file,broken
logger.database.MODE = broken
[log.broken]
TYPE = file
FILE_NAME = missing/debug.log`)
	m := log.NewManager()
	err := initManagedLoggers(m, cfg)
	defer m.Close()
	if _, ok := m.GetSharedWriter("broken"); ok {
		t.Fatal("failed writer registered")
	}
	if !errors.Is(err, os.ErrNotExist) || strings.Count(err.Error(), "broken") != 1 {
		t.Fatalf("expected one failure for shared writer: %v", err)
	}
	if m.GetLogger("database").GetLevel() != log.NONE {
		t.Fatal("unexpected fallback")
	}
	m.GetLogger("default").Log(0, log.Event{Level: log.INFO}, "still-running")
	data, err := os.ReadFile("bescom.log")
	if err != nil || !strings.Contains(string(data), "still-running") {
		t.Fatalf("healthy output: %q, %v", data, err)
	}
}
