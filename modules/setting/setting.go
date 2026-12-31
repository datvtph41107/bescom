package setting

import (
	"fmt"

	"gopkg.in/ini.v1"
)

const configFile = "conf/app.ini"

func Load() error {
	cfg, err := ini.Load(configFile)
	if err != nil {
		return fmt.Errorf("load config %q: %w", configFile, err)
	}

	loadServerFrom(cfg)
	loadLogGlobalFrom(cfg)

	return nil
}
