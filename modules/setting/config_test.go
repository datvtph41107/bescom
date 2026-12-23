package setting

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
)

const sharedINI = `[server]
HTTP_ADDR=::1
HTTP_PORT=9080

[log]
LEVEL=warn
logger.router.MODE=router
logger.db.MODE=console

[log.router]
MODE=console
LEVEL=debug
SLOW_THRESHOLD=3s

[database]
LOG_SQL=true

[log.db]
LEVEL=info
SLOW_THRESHOLD=500ms
`

func prepareStartup(t *testing.T) {
	t.Helper()
	oldApp, oldWork, oldConf, oldMode, oldLog := AppPath, AppWorkPath, CustomConf, RunMode, Log
	t.Cleanup(func() { AppPath, AppWorkPath, CustomConf, RunMode, Log = oldApp, oldWork, oldConf, oldMode, oldLog })
	oldServer := Server
	t.Cleanup(func() { Server = oldServer })
	t.Setenv("HTTP_ADDR", "")
	if err := os.Unsetenv("HTTP_ADDR"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "dev")
	t.Setenv("LOG_LEVEL", "error")
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("conf/app.ini", []byte(sharedINI), 0600); err != nil {
		t.Fatal(err)
	}
}

func checkConsumers(t *testing.T, mode string, c LogSettings) {
	t.Helper()
	if mode != "dev" || c.Level != log.ERROR || c.Router.Console == nil || c.Database.Console == nil {
		t.Fatal("incomplete settings")
	}
	router, db := c.Router.Console.Mode.Level, c.Database.Console.Mode.Level
	t.Logf("application=%s router=%s database=%s LOG_SQL=%t", c.Level, router, db, c.Database.LogSQL)
	if router != log.DEBUG || db != log.INFO || !c.Database.LogSQL || c.Router.SlowThreshold != 3*time.Second || c.Database.SlowThreshold != 500*time.Millisecond {
		t.Fatal("incorrect settings")
	}
}

func TestSingleStartup(t *testing.T) {
	prepareStartup(t)
	if err := InitWorkPathAndCommonConfig(); err != nil {
		t.Fatal(err)
	}
	if Log.Path != CustomConf || CustomConf != filepath.Join(AppWorkPath, "conf", "app.ini") {
		t.Fatal("incorrect config path")
	}
	checkConsumers(t, RunMode, Log)
	if Server.ListenAddr() != "[::1]:9080" {
		t.Fatal(Server)
	}
}

func TestConsumersAfterRemovingINI(t *testing.T) {
	prepareStartup(t)
	cfg, err := loadINI("conf/app.ini")
	if err != nil {
		t.Fatal(err)
	}
	// This file belongs only to the temporary test directory.
	if err := os.Remove("conf/app.ini"); err != nil {
		t.Fatal(err)
	}
	settings, err := loadCommonSettingsFrom(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkConsumers(t, settings.mode, settings.logs)
	if settings.server.ListenAddr() != "[::1]:9080" {
		t.Fatal(settings.server)
	}
}

func TestInvalidLateConsumerDoesNotPublish(t *testing.T) {
	prepareStartup(t)
	if err := InitWorkPathAndCommonConfig(); err != nil {
		t.Fatal(err)
	}
	previous := Log.Router.Console
	previousPath := CustomConf
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "production")
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(sharedINI, "LOG_SQL=true", "LOG_SQL=invalid", 1)
	if err := os.WriteFile("conf/app.ini", []byte(broken), 0600); err != nil {
		t.Fatal(err)
	}
	err := InitWorkPathAndCommonConfig()
	if err == nil || !strings.Contains(err.Error(), "LOG_SQL") {
		t.Fatalf("unexpected result: %v", err)
	}
	if CustomConf != previousPath || RunMode != "dev" || Log.Router.Console != previous {
		t.Fatal("failed startup changed published settings")
	}
}
