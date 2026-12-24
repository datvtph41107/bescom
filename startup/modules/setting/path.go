package setting

import (
	"fmt"
	"os"
	"path/filepath"
)

var AppPath, AppWorkPath, CustomConf string

type appPaths struct{ executable, work, config string }

// The working directory is the deployment root, including under go run.
func resolveAppPaths() (appPaths, error) {
	exe, err := os.Executable()
	if err != nil {
		return appPaths{}, fmt.Errorf("resolve executable: %w", err)
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return appPaths{}, fmt.Errorf("resolve executable path: %w", err)
	}
	work, err := os.Getwd()
	if err != nil {
		return appPaths{}, fmt.Errorf("resolve work path: %w", err)
	}
	return appPaths{executable: exe, work: work}, nil
}

func configFile(work, mode string) (string, error) {
	var name string
	switch mode {
	case "local":
		name = "app.ini"
	case "dev":
		name = "app.dev.ini"
	case "production":
		name = "app.production.ini"
	default:
		return "", fmt.Errorf("APP_ENV must be local, dev or production")
	}
	return filepath.Join(work, "conf", name), nil
}
