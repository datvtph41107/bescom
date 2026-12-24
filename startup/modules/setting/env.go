package setting

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type envValues map[string]string

func (e envValues) lookup(key string) (string, bool) {
	if v, ok := os.LookupEnv(key); ok {
		return v, true
	}
	v, ok := e[key]
	return v, ok
}

// Read only the optional .env in the selected work directory.
func readDotEnv(work string) (envValues, error) {
	values, err := readEnvFile(filepath.Join(work, ".env"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return values, err
}

func readEnvFile(path string) (envValues, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	m := envValues{}
	s := bufio.NewScanner(f)
	for n := 1; s.Scan(); n++ {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if !ok || k == "" || strings.ContainsAny(k, " \t\x00") || strings.ContainsRune(v, 0) {
			return nil, fmt.Errorf("%s:%d: expected KEY=VALUE", path, n)
		}
		if _, found := m[k]; found {
			continue // First definition wins, as on dev.
		}
		m[k] = strings.TrimSpace(v)
	}
	return m, s.Err()
}
