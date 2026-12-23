package setting

import (
	"errors"
	"fmt"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

var (
	RunMode string
	Log     LogSettings
	Server  ServerSettings
)

// Common-only callers do not need database or authentication credentials.
func InitWorkPathAndCommonConfig() error {
	_, err := initSettings(false)
	return err
}

// InitWebSettings reads .env and app.ini just once, before workers start.
func InitWebSettings() (WebConfig, error) { return initSettings(true) }

func initSettings(web bool) (WebConfig, error) {
	paths, err := resolveAppPaths()
	if err != nil {
		return WebConfig{}, err
	}
	env, envFile, err := readDotEnv()
	if err != nil {
		return WebConfig{}, fmt.Errorf("read .env: %w", err)
	}
	cfg, err := loadINI(paths.config)
	if err != nil {
		return WebConfig{}, err
	}
	settings, err := loadCommonSettingsFrom(cfg, env)
	if err != nil {
		return WebConfig{}, fmt.Errorf("load settings (config %q): %w", paths.config, err)
	}
	var result WebConfig
	if web {
		result, err = loadWebFrom(env, WebConfig{
			Environment: settings.mode,
			EnvFile:     envFile,
			LogLevel:    settings.logs.Level,
			Addr:        settings.server.ListenAddr(),
		})
		if err != nil {
			return WebConfig{}, fmt.Errorf("load web config: %w", err)
		}
	}
	settings.logs.Path = paths.config
	AppPath, AppWorkPath, CustomConf = paths.executable, paths.work, paths.config
	RunMode, Log, Server = settings.mode, settings.logs, settings.server
	return result, nil
}

type commonSettings struct {
	mode   string
	logs   LogSettings
	server ServerSettings
}

// The parsed INI is shared by sequential consumers, never published.
func loadCommonSettingsFrom(cfg *ini.File, env envValues) (commonSettings, error) {
	mode, ok := env.lookup("APP_ENV")
	if !ok {
		mode = "local"
	}
	switch mode {
	case "local", "dev", "production":
	default:
		return commonSettings{}, errors.New("APP_ENV must be local, dev or production")
	}
	override, err := env.logLevelOverride()
	if err != nil {
		return commonSettings{}, err
	}
	logs, err := loadLogFrom(cfg, log.INFO, override)
	if err != nil {
		return commonSettings{}, err
	}
	server, err := loadServerFrom(cfg, env, mode)
	if err != nil {
		return commonSettings{}, err
	}
	return commonSettings{mode: mode, logs: logs, server: server}, nil
}
