package setting

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

func initAllLoggers(cfg *ini.File) {
	if err := initManagedLoggers(log.GetManager(), cfg); err != nil {
		// Diagnostics must still work if all configured outputs failed.
		fmt.Fprintln(os.Stderr, err)
	}
}

func initManagedLoggers(manager *log.LoggerManager, cfg *ini.File) error {
	sec, err := cfg.GetSection("log")
	if err != nil {
		manager.GetLogger(log.DEFAULT).ReplaceAllWriters()
		return nil
	}

	keys := sec.KeysHash()
	mode, present := keys["MODE"]
	if !present {
		mode = "console"
	}
	setup := logSetup{manager: manager, cfg: cfg, level: configuredLevel(keys, log.INFO)}
	for _, name := range []string{log.DEFAULT, "router", "database", "access"} {
		// An explicit empty route disables the logger. Access is opt-in.
		route, present := keys["logger."+name+".MODE"]
		if !present && name != "access" {
			route = mode
		}
		setup.initLoggerByName(name, route)
	}
	return errors.Join(setup.errs...)
}

// Only startup needs to remember unavailable names. They never enter the manager.
type logSetup struct {
	manager     *log.LoggerManager
	cfg         *ini.File
	level       log.Level
	unavailable map[string]bool
	errs        []error
}

func (s *logSetup) initLoggerByName(name, route string) {
	var writers []log.EventWriter
	for token := range strings.SplitSeq(route, ",") {
		key := strings.TrimSpace(token)
		if key == "" {
			continue
		}
		if w, ok := s.writer(key); ok {
			writers = append(writers, w)
		}
	}
	s.manager.GetLogger(name).ReplaceAllWriters(writers...)
}

func (s *logSetup) writer(name string) (log.EventWriter, bool) {
	if w, ok := s.manager.GetSharedWriter(name); ok {
		return w, true
	}
	if s.unavailable[name] {
		return log.EventWriter{}, false
	}

	mode, option := loadLogModeByName(s.cfg, name, s.level)
	if option != nil {
		w, err := s.manager.NewSharedWriter(name, mode, option)
		if err == nil {
			return w, true
		}
		s.errs = append(s.errs, fmt.Errorf("open log writer %q: %w", name, err))
	}
	if s.unavailable == nil {
		s.unavailable = make(map[string]bool)
	}
	s.unavailable[name] = true
	return log.EventWriter{}, false
}

// Only the level is inherited. Read local keys to avoid implicit INI inheritance.
func loadLogModeByName(cfg *ini.File, name string, level log.Level) (log.WriterMode, log.WriterOption) {
	var keys map[string]string
	if sec, err := cfg.GetSection("log." + name); err == nil {
		keys = sec.KeysHash()
	}
	mode := log.WriterMode{Level: configuredLevel(keys, level)}
	if mode.Level == log.NONE {
		return mode, nil
	}
	kind := keys["TYPE"]
	if name == "console" || name == "file" {
		if kind != "" && kind != name {
			return mode, nil
		}
		kind = name
	}
	switch kind {
	case "console":
		mode.Colorize = log.CanColorStderr
		if value, err := strconv.ParseBool(keys["COLORIZE"]); err == nil {
			mode.Colorize = value
		}
		return mode, log.WriterConsoleOption{}
	case "file":
		filename := keys["FILE_NAME"]
		if filename == "" && name == "file" {
			filename = "bescom.log"
		}
		if filename != "" {
			return mode, log.WriterFileOption{FileName: filename}
		}
	}
	return mode, nil
}

func configuredLevel(keys map[string]string, fallback log.Level) log.Level {
	if value, ok := keys["LEVEL"]; ok {
		return log.LevelFromString(value)
	}
	return fallback
}
