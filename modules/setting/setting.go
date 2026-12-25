package setting

import (
	"fmt"
	"strconv"

	"gopkg.in/ini.v1"
)

// Config contains only settings consumed by the current web command.
type Config struct {
	HTTPPort int
}

func Load(path string) (Config, error) {
	cfg, err := ini.Load(path)
	if err != nil {
		return Config{}, fmt.Errorf("load config %q: %w", path, err)
	}

	section, err := cfg.GetSection("server")
	if err != nil {
		return Config{}, fmt.Errorf("missing [server] in %q", path)
	}
	key, err := section.GetKey("HTTP_PORT")
	if err != nil {
		return Config{}, fmt.Errorf("missing [server] HTTP_PORT in %q", path)
	}

	port, err := strconv.Atoi(key.String())
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("[server] HTTP_PORT must be an integer from 1 to 65535")
	}

	return Config{HTTPPort: port}, nil
}
