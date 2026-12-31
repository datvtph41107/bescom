package setting

import (
	"fmt"

	"gopkg.in/ini.v1"
)

const configFile = "conf/app.ini"

// Load initializes the process once, before consumers start. The process owns
// shutdown of the log manager. Writer failures are nonfatal.
func Load() error {
	cfg, err := ini.Load(configFile)
	if err != nil {
		return fmt.Errorf("load config %q: %w", configFile, err)
	}

	initAllLoggers(cfg)
	loadServerFrom(cfg)
	loadDatabaseFrom(cfg)

	return nil
}
