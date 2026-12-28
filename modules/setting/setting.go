// Package setting holds configuration loaded once before the web server starts.
package setting

import (
	"fmt"

	"gopkg.in/ini.v1"
)

const configFile = "conf/app.ini"

// Load initializes package settings before any concurrent readers start.
func Load() error {
	cfg, err := ini.Load(configFile)
	if err != nil {
		return fmt.Errorf("load config %q: %w", configFile, err)
	}

	loadServerFrom(cfg)
	return nil
}
