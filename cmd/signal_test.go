package cmd

import (
	"bytes"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
)

func TestSignalStopsServerNormally(t *testing.T) {
	oldAddr, oldPort := setting.HTTPAddr, setting.HTTPPort
	t.Cleanup(func() {
		_ = log.GetManager().Close()
		setting.HTTPAddr, setting.HTTPPort = oldAddr, oldPort
	})
	t.Chdir(t.TempDir())
	if err := os.Mkdir("conf", 0o700); err != nil {
		t.Fatal(err)
	}
	config := "[server]\nHTTP_ADDR=127.0.0.1\nHTTP_PORT=0\n[log]\nMODE=file\n"
	if err := os.WriteFile("conf/app.ini", []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	exit := make(chan int, 1)
	go func() { exit <- RunMainApp(NewMainApp("test"), "bescom", "web") }()
	// The signal must not arrive before RunMainApp handles it: by default it
	// would kill the test process.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if data, _ := os.ReadFile("bescom.log"); bytes.Contains(data, []byte("Listening on")) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("server did not start")
		}
	}
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := self.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case code := <-exit:
		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
	if data, _ := os.ReadFile("bescom.log"); bytes.Count(data, []byte("HTTP server stopped")) != 1 {
		t.Fatalf("shutdown log: %s", data)
	}
}
