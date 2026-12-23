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

func (e envValues) get(key string) string {
	v, _ := e.lookup(key)
	return v
}

// Read .env as a fallback only. Never modify the process environment.
func readDotEnv() (envValues, string, error) {
	path, err := filepath.Abs(".env")
	if err != nil {
		return nil, "", err
	}
	values, err := readEnvFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", nil
	}
	return values, path, err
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
