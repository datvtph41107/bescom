package setting

import "fmt"

var (
	RunMode string
	Log     LogSettings
)

// Run once before workers start. Publish only after every input is valid.
// The parsed INI and environment map do not outlive startup.
func InitWorkPathAndCommonConfig() error {
	paths, err := resolveAppPaths()
	if err != nil {
		return err
	}
	env, err := readDotEnv(paths.work)
	if err != nil {
		return fmt.Errorf("read .env: %w", err)
	}
	mode, ok := env.lookup("APP_ENV")
	if !ok {
		mode = "local"
	}
	paths.config, err = configFile(paths.work, mode)
	if err != nil {
		return err
	}
	cfg, err := loadINI(paths.config)
	if err != nil {
		return err
	}
	logs, err := loadLogFrom(cfg, env)
	if err != nil {
		return fmt.Errorf("config %q: %w", paths.config, err)
	}
	AppPath, AppWorkPath, CustomConf = paths.executable, paths.work, paths.config
	RunMode, Log = mode, logs
	return nil
}
