package setting

import (
	"fmt"

	"gopkg.in/ini.v1"
)

const configFile = "conf/app.ini"

type Config struct {
	Server Server
}

// Load reads the required configuration relative to the working directory.
func Load() (Config, error) {
	cfg, err := ini.Load(configFile)
	if err != nil {
		return Config{}, fmt.Errorf("load config %q: %w", configFile, err)
	}

	server, err := loadServerFrom(cfg)
	if err != nil {
		return Config{}, err
	}
	return Config{Server: server}, nil
}
