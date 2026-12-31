package setting

import (
	"os"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
)

func TestLoggerIdentityAcrossStartup(t *testing.T) {
	t.Chdir(t.TempDir())
	oldAddr, oldPort := HTTPAddr, HTTPPort
	t.Cleanup(func() {
		_ = log.GetManager().Close()
		HTTPAddr, HTTPPort = oldAddr, oldPort
	})
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("conf/app.ini", []byte("[log]\nMODE=file\nLEVEL=Debug\n"), 0600); err != nil {
		t.Fatal(err)
	}
	early := log.GetLogger("router")
	access := log.GetLogger("access")
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	late := log.GetLogger("router")
	early.Debug("EARLY")
	late.Debug("LATE")
	access.Error("must stay off")
	if early != late || early == access || early.GetLevel() != log.DEBUG || access.GetLevel() != log.NONE {
		t.Errorf("same router=%t, early=%v, late=%v, access=%v", early == late, early.GetLevel(), late.GetLevel(), access.GetLevel())
	}
	if err := log.GetManager().Close(); err != nil {
		t.Fatal(err)
	}
	if early.GetLevel() != log.NONE {
		t.Error("closed file still attached")
	}
	data, err := os.ReadFile("bescom.log")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "EARLY") != 1 || strings.Count(string(data), "LATE") != 1 || strings.Count(string(data), "\n") != 2 {
		t.Fatalf("unexpected log: %s", data)
	}
}
