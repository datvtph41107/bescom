package cmd

import (
	"bytes"
	"testing"
)

func TestCLI(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "invalid-marker")
	for _, arg := range []string{"--version", "--help", "--unknown", "webb", "--env=dev", "--env-file=dev.env", "--config="} {
		app := NewMainApp(AppVersion{Version: "test", Extra: " build"})
		var out, diag bytes.Buffer
		app.Writer = &out
		app.ErrWriter = &diag
		code := RunMainApp(app, "bescom", arg)
		if arg == "--version" {
			if code != 0 || out.String() != "bescom version test build\n" {
				t.Fatalf("%v %q", code, out.String())
			}
		} else if code != 1 || out.Len() != 0 {
			t.Fatalf("%s: %v", arg, code)
		}
		if diag.Len() != 0 {
			t.Fatal(diag.String())
		}
	}
}
