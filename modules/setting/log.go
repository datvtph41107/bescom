package setting

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

// LogSettings contains only configuration. No queues, files or workers.
type LogSettings struct {
	Level    log.Level
	Path     string
	Router   RouterSettings
	Database DatabaseLogSettings
	Access   *log.ConsoleConfig
}

type RouterSettings struct {
	Console       *log.ConsoleConfig
	SlowThreshold time.Duration
}

type DatabaseLogSettings struct {
	Console       *log.ConsoleConfig
	SlowThreshold time.Duration
	LogSQL        bool
}

func loadLogGlobalFrom(sec *ini.Section, fallback, override log.Level) (log.Level, error) {
	level, err := readLevel(sec, fallback)
	if err != nil {
		return log.UNDEFINED, err
	}
	if override != log.UNDEFINED {
		return override, nil
	}
	return level, nil
}

// loadLogFrom only consumes the parsed configuration. No filesystem access.
func loadLogFrom(cfg *ini.File, fallback, override log.Level) (LogSettings, error) {
	var result LogSettings
	sec, err := cfg.GetSection("log")
	if err != nil {
		return LogSettings{}, errors.New("missing [log]")
	}

	result.Level, err = loadLogGlobalFrom(sec, fallback, override)
	if err != nil {
		return LogSettings{}, err
	}
	switch sec.Key("logger.access.MODE").String() {
	case "":
	case "console":
		result.Access = &log.ConsoleConfig{Name: "access", Mode: log.WriterMode{
			Level: log.INFO, Prefix: "[access] ", Flags: log.FlagsFromBits(log.Ldate | log.Ltime | log.LUTC),
		}}
	default:
		return LogSettings{}, errors.New("logger.access.MODE must be empty or console")
	}
	result.Router, err = routerConfig(cfg, sec, result.Level)
	if err != nil {
		return LogSettings{}, err
	}
	result.Database, err = databaseLogConfig(cfg, sec)
	if err != nil {
		return LogSettings{}, err
	}
	return result, nil
}

func routerConfig(cfg *ini.File, sec *ini.Section, fallback log.Level) (RouterSettings, error) {
	name := ","
	if sec.HasKey("logger.router.MODE") {
		name = sec.Key("logger.router.MODE").String()
		if name == "" {
			return RouterSettings{}, nil
		}
	}
	if name == "," {
		name = sec.Key("MODE").MustString("console")
	}
	if name == "" || strings.Contains(name, ",") {
		return RouterSettings{}, errors.New("expected one router mode")
	}
	mode := cfg.Section("log." + name)
	kind := mode.Key("MODE").MustString(name)
	if kind != "console" {
		return RouterSettings{}, errors.New("router requires MODE=console")
	}

	level, err := readWriterLevel(mode, fallback)
	if err != nil {
		return RouterSettings{}, err
	}
	// The threshold belongs to the router even if its writer mode is an alias.
	threshold, err := slowThreshold(cfg.Section("log.router"))
	if err != nil {
		return RouterSettings{}, err
	}
	// The router writes to stderr even when stdout is redirected.
	colorize := sec.Key("COLORIZE").MustBool(log.CanColorStderr)
	console := &log.ConsoleConfig{Name: name, Mode: log.WriterMode{
		Colorize: mode.Key("COLORIZE").MustBool(colorize),
		Level:    level,
		Prefix:   mode.Key("PREFIX").String(),
	}}
	return RouterSettings{Console: console, SlowThreshold: threshold}, nil
}

// readWriterLevel lets only an explicit writer setting replace the
// resolved application level. HasKey also searches parent sections.
func readWriterLevel(mode *ini.Section, application log.Level) (log.Level, error) {
	if !slices.Contains(mode.KeyStrings(), "LEVEL") {
		return application, nil
	}
	return readLevel(mode, application)
}

func readLevel(sec *ini.Section, fallback log.Level) (log.Level, error) {
	if !sec.HasKey("LEVEL") {
		return fallback, nil
	}
	if level := parseLogLevel(sec.Key("LEVEL").String()); level != log.UNDEFINED {
		return level, nil
	}
	return log.UNDEFINED, errors.New("invalid LEVEL in [" + sec.Name() + "]")
}

func slowThreshold(sec *ini.Section) (time.Duration, error) {
	if !sec.HasKey("SLOW_THRESHOLD") {
		return 0, nil
	}
	d, err := time.ParseDuration(sec.Key("SLOW_THRESHOLD").String())
	if err != nil || d < 0 {
		return 0, errors.New("invalid [" + sec.Name() + "] SLOW_THRESHOLD: expected a non-negative duration such as 500ms or 3s")
	}
	return d, nil
}

func databaseLogConfig(cfg *ini.File, sec *ini.Section) (DatabaseLogSettings, error) {
	switch sec.Key("logger.db.MODE").String() {
	case "":
		return DatabaseLogSettings{}, nil
	case "console":
	default:
		return DatabaseLogSettings{}, errors.New("logger.db.MODE must be empty or console")
	}
	var logSQL bool
	if database, err := cfg.GetSection("database"); err == nil && database.HasKey("LOG_SQL") {
		logSQL, err = database.Key("LOG_SQL").Bool()
		if err != nil {
			return DatabaseLogSettings{}, errors.New("expected boolean [database] LOG_SQL")
		}
	}
	mode := cfg.Section("log.db")
	defaultLevel := log.WARN
	if logSQL {
		defaultLevel = log.INFO
	}
	level, err := readLevel(mode, defaultLevel)
	if err != nil {
		return DatabaseLogSettings{}, err
	}
	threshold, err := slowThreshold(mode)
	if err != nil {
		return DatabaseLogSettings{}, err
	}
	console := &log.ConsoleConfig{Name: "db", Mode: log.WriterMode{
		// A backlog of SQL diagnostics should not hide a failed query.
		PrioritizeErrors: level <= log.DEBUG || (logSQL && level == log.INFO),
		Level:            level,
		Prefix:           "[db] ",
		Flags:            log.FlagsFromBits(log.Ldate | log.Ltime | log.LUTC | log.Llevelinitial),
	}}
	return DatabaseLogSettings{Console: console, SlowThreshold: threshold, LogSQL: logSQL}, nil
}

// logLevelEnv keeps the existing web loader's default for legacy callers.
func (e envValues) logLevelEnv() (log.Level, error) {
	level, err := e.logLevelOverride()
	if err == nil && level == log.UNDEFINED {
		return log.INFO, nil
	}
	return level, err
}

// Absence preserves the INI level. An explicit empty value is invalid.
func (e envValues) logLevelOverride() (log.Level, error) {
	value, ok := e.lookup("LOG_LEVEL")
	if !ok {
		return log.UNDEFINED, nil
	}
	level := parseLogLevel(value)
	if level == log.UNDEFINED {
		return level, errors.New("LOG_LEVEL must be trace, debug, info, warn, warning or error")
	}
	return level, nil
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
