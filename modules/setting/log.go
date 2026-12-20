package setting

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

type RouterConfig struct {
	Writer        log.EventWriter
	SlowThreshold time.Duration
}

// LoadRouterConfig reads the policy once. A nil writer disables router logging.
func LoadRouterConfig(path string, fallback log.Level) (RouterConfig, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return RouterConfig{}, nil
	}
	if err != nil {
		return RouterConfig{}, err
	}
	cfg, err := ini.Load(data)
	if err != nil {
		return RouterConfig{}, errors.New("invalid logging INI")
	}
	sec, err := cfg.GetSection("log")
	if err != nil {
		return RouterConfig{}, errors.New("missing [log]")
	}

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
