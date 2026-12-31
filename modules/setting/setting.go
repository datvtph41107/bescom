package setting

import (
	"fmt"
	"path/filepath"

	"gopkg.in/ini.v1"
)

const configFile = "conf/app.ini"

// Absolute paths in use. Relative paths in app.ini start from WorkPath.
var (
	WorkPath   string
	ConfigFile string
)

// Load initializes the process once, before consumers start. The process owns
// shutdown of the log manager. Writer failures are nonfatal.
func Load() error {
	cfg, err := ini.Load(configFile)
	if err != nil {
		return fmt.Errorf("load config %q: %w", configFile, err)
	}

	if WorkPath, err = filepath.Abs("."); err != nil {
		return fmt.Errorf("resolve working directory: %w", err)
	}
	ConfigFile = filepath.Join(WorkPath, configFile)

	initAllLoggers(cfg)
	loadServerFrom(cfg)
	loadDatabaseFrom(cfg)

	return nil
}
