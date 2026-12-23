package setting

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
)

// NewWriters bridges validated settings to the existing API and pgx consumers.
// Call once for each run, after validation. No INI is opened here.
func (s LogSettings) NewWriters() LogConfig {
	return LogConfig{
		Path: s.Path, Level: s.Level,
		Access:   s.Access.NewWriter(),
		Router:   RouterConfig{Writer: s.Router.Console.NewWriter(), SlowThreshold: s.Router.SlowThreshold},
		Database: DatabaseLogConfig{Writer: s.Database.Console.NewWriter(), SlowThreshold: s.Database.SlowThreshold, LogSQL: s.Database.LogSQL},
	}
}

// LogConfig is the existing runtime contract for api and db.
type LogConfig struct {
	Level    log.Level // Application threshold, also inherited by the router.
	Path     string    // Absolute path of the loaded INI, empty when absent.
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
	return readLogConfig(path, fallback, log.UNDEFINED, false)
}

// ResolveLogConfig requires the INI only when selected explicitly by the operator.
func ResolveLogConfig(file string, fallback log.Level) (LogConfig, error) {
	if file == "" {
		return LoadLogConfig("conf/app.ini", fallback)
	}
	return readLogConfig(file, fallback, log.UNDEFINED, true)
}

func readLogConfig(file string, fallback, override log.Level, required bool) (result LogConfig, err error) {
	path, err := filepath.Abs(file)
	if err != nil {
		return LogConfig{}, err
	}
	cfg, err := loadINI(path)
	if !required && errors.Is(err, os.ErrNotExist) {
		return LogConfig{}, nil
	}
	if err != nil {
		return LogConfig{}, err
	}
	settings, err := loadLogFrom(cfg, fallback, override)
	if err != nil {
		return LogConfig{}, fmt.Errorf("config %q: %w", path, err)
	}
	settings.Path = path
	result = settings.NewWriters()
	return result, nil
}
