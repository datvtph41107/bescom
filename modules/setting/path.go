package setting

import (
	"fmt"
	"os"
	"path/filepath"
)

// Set once during startup, before any workers are started.
var (
	AppPath     string
	AppWorkPath string
	CustomConf  string
)

type appPaths struct {
	executable, work, config string
}

func resolveAppPaths() (appPaths, error) {
	executable, err := os.Executable()
	if err != nil {
		return appPaths{}, fmt.Errorf("resolve executable: %w", err)
	}
	appPath, err := filepath.Abs(executable)
	if err != nil {
		return appPaths{}, fmt.Errorf("resolve executable path: %w", err)
	}
	workPath, err := os.Getwd()
	if err != nil {
		return appPaths{}, fmt.Errorf("resolve working directory: %w", err)
	}

	return appPaths{executable: appPath, work: workPath, config: filepath.Join(workPath, "conf", "app.ini")}, nil
}
