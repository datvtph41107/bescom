package setting

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

type LogConfig struct {
	Path     string // Absolute path of the loaded INI, empty when absent.
	Router   RouterConfig
	Database DatabaseLogConfig
	Access   log.EventWriter
}

type DatabaseLogConfig struct {
	LogSQL        bool
	Writer        log.EventWriter
	SlowThreshold time.Duration
}

type RouterConfig struct {
	Writer        log.EventWriter
	SlowThreshold time.Duration
}

// LoadLogConfig preserves the optional-file contract used by existing callers.
func LoadLogConfig(path string, fallback log.Level) (LogConfig, error) {
	return readLogConfig(path, fallback, false)
}

// ResolveLogConfig requires the INI only when selected explicitly by the operator.
func ResolveLogConfig(file string, fallback log.Level) (LogConfig, error) {
	if file == "" {
		return LoadLogConfig("conf/app.ini", fallback)
	}
	return readLogConfig(file, fallback, true)
}

func readLogConfig(file string, fallback log.Level, required bool) (result LogConfig, err error) {
	path, err := filepath.Abs(file)
	if err != nil {
		return LogConfig{}, err
	}
	data, err := os.ReadFile(path)
	if !required && errors.Is(err, os.ErrNotExist) {
		return LogConfig{}, nil
	}
	if err != nil {
		return LogConfig{}, err
	}
	defer func() {
		if err != nil {
			err = fmt.Errorf("config %q: %w", path, err)
		}
	}()
	cfg, err := ini.Load(data)
	if err != nil {
		return LogConfig{}, errors.New("invalid logging INI")
	}
	sec, err := cfg.GetSection("log")
	if err != nil {
		return LogConfig{}, errors.New("missing [log]")
	}

	result.Path = path
	switch sec.Key("logger.access.MODE").String() {
	case "":
	case "console":
		result.Access = log.NewEventWriterConsole("access", log.WriterMode{
			Level: log.INFO, Prefix: "[access] ", Flags: log.FlagsFromBits(log.Ldate | log.Ltime | log.LUTC),
			WriterOption: log.WriterConsoleOption{Stderr: true},
		})
	default:
		return LogConfig{}, errors.New("logger.access.MODE must be empty or console")
	}
	result.Router, err = routerConfig(cfg, sec, fallback)
	if err != nil {
		return LogConfig{}, err
	}
	result.Database, err = databaseLogConfig(cfg, sec)
	if err != nil {
		return LogConfig{}, err
	}
	return result, nil
}

func routerConfig(cfg *ini.File, sec *ini.Section, fallback log.Level) (RouterConfig, error) {
	name := ","
	if sec.HasKey("logger.router.MODE") {
		name = sec.Key("logger.router.MODE").String()
		if name == "" {
			return RouterConfig{}, nil
		}
	}
	if name == "," {
		name = sec.Key("MODE").MustString("console")
	}
	if name == "" || strings.Contains(name, ",") {
		return RouterConfig{}, errors.New("expected one router mode")
	}
	mode := cfg.Section("log." + name)
	kind := mode.Key("MODE").MustString(name)
	if kind != "console" {
		return RouterConfig{}, errors.New("router requires MODE=console")
	}

	level, err := readLevel(sec, fallback)
	if err != nil {
		return RouterConfig{}, err
	}
	level, err = readLevel(mode, level)
	if err != nil {
		return RouterConfig{}, err
	}
	// The threshold belongs to the router even if its writer mode is an alias.
	threshold, err := slowThreshold(cfg.Section("log.router"))
	if err != nil {
		return RouterConfig{}, err
	}
	// The router writes to stderr even when stdout is redirected.
	colorize := sec.Key("COLORIZE").MustBool(log.CanColorStderr)
	writer, err := log.NewEventWriter(name, kind, log.WriterMode{
		Colorize:     mode.Key("COLORIZE").MustBool(colorize),
		Level:        level,
		Prefix:       mode.Key("PREFIX").String(),
		WriterOption: log.WriterConsoleOption{Stderr: true},
	})
	if err != nil {
		return RouterConfig{}, err
	}
	return RouterConfig{Writer: writer, SlowThreshold: threshold}, nil
}

func readLevel(sec *ini.Section, fallback log.Level) (log.Level, error) {
	if !sec.HasKey("LEVEL") {
		return fallback, nil
	}
	value := strings.ToLower(sec.Key("LEVEL").String())
	if value == "warning" {
		return log.WARN, nil
	}
	for level := log.TRACE; level <= log.ERROR; level++ {
		if value == level.String() {
			return level, nil
		}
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

func databaseLogConfig(cfg *ini.File, sec *ini.Section) (DatabaseLogConfig, error) {
	switch sec.Key("logger.db.MODE").String() {
	case "":
		return DatabaseLogConfig{}, nil
	case "console":
	default:
		return DatabaseLogConfig{}, errors.New("logger.db.MODE must be empty or console")
	}
	var logSQL bool
	if database, err := cfg.GetSection("database"); err == nil && database.HasKey("LOG_SQL") {
		logSQL, err = database.Key("LOG_SQL").Bool()
		if err != nil {
			return DatabaseLogConfig{}, errors.New("expected boolean [database] LOG_SQL")
		}
	}
	mode := cfg.Section("log.db")
	defaultLevel := log.WARN
	if logSQL {
		defaultLevel = log.INFO
	}
	level, err := readLevel(mode, defaultLevel)
	if err != nil {
		return DatabaseLogConfig{}, err
	}
	threshold, err := slowThreshold(mode)
	if err != nil {
		return DatabaseLogConfig{}, err
	}
	writer := log.NewEventWriterConsole("db", log.WriterMode{
		// A backlog of SQL diagnostics should not hide a failed query.
		PrioritizeErrors: level <= log.DEBUG || (logSQL && level == log.INFO),
		Level:            level,
		Prefix:           "[db] ",
		Flags:            log.FlagsFromBits(log.Ldate | log.Ltime | log.LUTC | log.Llevelinitial),
		WriterOption:     log.WriterConsoleOption{Stderr: true},
	})
	return DatabaseLogConfig{Writer: writer, SlowThreshold: threshold, LogSQL: logSQL}, nil
}
