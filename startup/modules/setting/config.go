package setting

import (
	"fmt"
	"os"

	"gopkg.in/ini.v1"
)

// loadINI reads a single startup snapshot. Callers own path resolution
// and decide whether a missing file is allowed.
func loadINI(path string) (*ini.File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg, err := ini.Load(data)
	if err != nil {
		// A parser error can contain credentials from the offending line.
		return nil, fmt.Errorf("config %q: invalid INI", path)
	}
	return cfg, nil
}
