package setting

import (
	"errors"
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	original := HTTPPort
	t.Cleanup(func() { HTTPPort = original })
	t.Setenv("HTTP_PORT", "9091")
	t.Chdir(t.TempDir())
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(configFile, []byte("[server]\nHTTP_PORT = 9090\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	if HTTPPort != "9090" {
		t.Fatalf("HTTPPort = %q, want 9090 from file", HTTPPort)
	}
}

func TestLoadErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := Load(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load error = %v, want missing file", err)
	}
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configFile, []byte("[server\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Load(); err == nil {
		t.Fatal("expected malformed INI to fail")
	}
}
