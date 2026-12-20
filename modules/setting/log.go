package setting

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

type HTTPLogConfig struct {
	Router RouterConfig
	Access log.EventWriter
}

type RouterConfig struct {
	Writer        log.EventWriter
	SlowThreshold time.Duration
}

// LoadHTTPLogConfig reads both channels once. Access is opt-in and independent
// of router mode, LOG_LEVEL and the slow request threshold.
func LoadHTTPLogConfig(path string, fallback log.Level) (HTTPLogConfig, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return HTTPLogConfig{}, nil
	}
	if err != nil {
		return HTTPLogConfig{}, err
	}
	cfg, err := ini.Load(data)
	if err != nil {
		return HTTPLogConfig{}, errors.New("invalid logging INI")
	}
	sec, err := cfg.GetSection("log")
	if err != nil {
		return HTTPLogConfig{}, errors.New("missing [log]")
	}

	var result HTTPLogConfig
	switch sec.Key("logger.access.MODE").String() {
	case "":
	case "console":
		result.Access = log.NewEventWriterConsole("access", log.WriterMode{
			Level: log.INFO, Prefix: "[access] ", Flags: log.FlagsFromBits(log.Ldate | log.Ltime | log.LUTC),
			WriterOption: log.WriterConsoleOption{Stderr: true},
		})
	default:
		return HTTPLogConfig{}, errors.New("logger.access.MODE must be empty or console")
	}
	result.Router, err = routerConfig(cfg, sec, fallback)
	if err != nil {
		return HTTPLogConfig{}, err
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
	var threshold time.Duration
	router := cfg.Section("log.router")
	if router.HasKey("SLOW_THRESHOLD") {
		threshold, err = time.ParseDuration(router.Key("SLOW_THRESHOLD").String())
		if err != nil || threshold < 0 {
			return RouterConfig{}, errors.New("invalid [log.router] SLOW_THRESHOLD: expected a non-negative duration such as 500ms or 3s")
		}
	}
	writer, err := log.NewEventWriter(name, kind, log.WriterMode{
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
