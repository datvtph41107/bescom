package setting

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestStartupPaths(t *testing.T) {
	oldLog := Log
	t.Cleanup(func() { Log = oldLog })
	oldApp, oldWork, oldConf, oldMode := AppPath, AppWorkPath, CustomConf, RunMode
	t.Cleanup(func() { AppPath, AppWorkPath, CustomConf, RunMode = oldApp, oldWork, oldConf, oldMode })
	root := t.TempDir()
	oldServer := Server
	t.Cleanup(func() { Server = oldServer })
	t.Setenv("HTTP_ADDR", "")
	if err := os.Unsetenv("HTTP_ADDR"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("APP_ENV", "production")
	if err := InitWorkPathAndCommonConfig(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing INI: %v", err)
	}
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("conf/app.ini", []byte("[log]\nLEVEL=info\n"), 0600); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"local", "dev", "production"} {
		t.Setenv("APP_ENV", mode)
		if err := InitWorkPathAndCommonConfig(); err != nil {
			t.Fatal(err)
		}
		if AppPath != exe || AppWorkPath != root || CustomConf != filepath.Join(root, "conf", "app.ini") || RunMode != mode {
			t.Fatalf("%s %s %s %s", AppPath, AppWorkPath, CustomConf, RunMode)
		}
	}
}
