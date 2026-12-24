package setting

import (
	"errors"
	"strings"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

type LogSettings struct{ Level log.Level }

// Validate the selected INI even when the environment overrides its level.
func loadLogFrom(cfg *ini.File, env envValues) (LogSettings, error) {
	sec, err := cfg.GetSection("log")
	if err != nil {
		return LogSettings{}, errors.New("missing [log]")
	}
	level := log.INFO
	if key, err := sec.GetKey("LEVEL"); err == nil {
		level = parseLogLevel(key.String())
		if level == log.UNDEFINED {
			return LogSettings{}, errors.New("invalid LEVEL in [log]")
		}
	}
	if value, ok := env.lookup("LOG_LEVEL"); ok {
		level = parseLogLevel(value)
		if level == log.UNDEFINED {
			return LogSettings{}, errors.New("LOG_LEVEL must be trace, debug, info, warn, warning or error")
		}
	}
	return LogSettings{Level: level}, nil
}

func parseLogLevel(raw string) log.Level {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "warning" {
		return log.WARN
	}
	for level := log.TRACE; level <= log.ERROR; level++ {
		if value == level.String() {
			return level
		}
	}
	return log.UNDEFINED
}
