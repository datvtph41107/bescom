package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionWithoutConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	app := NewMainApp("test")
	var out bytes.Buffer
	app.Writer = &out

	if code := RunMainApp(app, "bescom", "--version"); code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(out.String(), "test") {
		t.Fatalf("version output = %q", out.String())
	}
}

func TestWebRequiresConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"bescom"}, {"bescom", "web"}} {
		if code := RunMainApp(NewMainApp("test"), args...); code != 1 {
			t.Fatalf("%v: exit code = %d; want 1", args, code)
		}
	}
}
