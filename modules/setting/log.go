package setting

import (
	"github.com/datvtph41107/bescom/modules/log"

	"gopkg.in/ini.v1"
)

var Log struct {
	Mode  string
	Level log.Level
}

func loadLogGlobalFrom(cfg *ini.File) {
	sec := cfg.Section("log")

	Log.Mode = sec.Key("MODE").MustString("console")

	Log.Level = log.LevelFromString(
		sec.Key("LEVEL").MustString(log.INFO.String()),
	)
}

func resolveLoggerMode(
	sec *ini.Section,
	name string,
	globalMode string,
) string {
	key, err := sec.GetKey("logger." + name + ".MODE")
	if err != nil {
		if name == "access" {
			return ""
		}

		return globalMode
	}

	mode := key.String()

	if mode == "," {
		return globalMode
	}

	return mode
}

func loadLogModeByName(
	cfg *ini.File,
	name string,
	level log.Level,
) (string, log.WriterMode) {
	writerType := name

	mode := log.WriterMode{
		Level: level,
	}

	sec, err := cfg.GetSection("log." + name)
	if err != nil {
		return writerType, mode
	}

	for _, key := range sec.Keys() {
		switch key.Name() {
		case "MODE":
			if value := key.String(); value != "" {
				writerType = value
			}

		case "LEVEL":
			if value := key.String(); value != "" {
				mode.Level = log.LevelFromString(value)
			}
		}
	}

	return writerType, mode
}
