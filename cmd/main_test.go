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

func TestWebHelpWithoutConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	app := NewMainApp("test")
	var out bytes.Buffer
	app.Writer = &out
	if code := RunMainApp(app, "bescom", "web", "--help"); code != 0 || out.Len() == 0 {
		t.Fatalf("web help returned %d with output %q", code, out.String())
	}
}

func TestWebRejectsArgumentsBeforeLoadingConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	err := NewMainApp("test").Run(t.Context(), []string{"bescom", "web", "extra"})
	if err == nil || !strings.Contains(err.Error(), `unexpected argument "extra"`) {
		t.Fatalf("expected argument error before missing file, got %v", err)
	}
}

func TestCommandErrorReportedOnce(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tc := range []struct {
		args string
		want string
	}{
		{"--wat", "Incorrect Usage: flag provided but not defined: -wat"},
		{"web --wat", "Incorrect Usage: flag provided but not defined: -wat"},
		{"web extra", `unexpected argument "extra"`},
		{"web", `load config "conf/app.ini"`},
	} {
		t.Run(tc.args, func(t *testing.T) {
			app := NewMainApp("test")
			var out, diagnostics bytes.Buffer
			app.Writer, app.ErrWriter = &out, &diagnostics
			args := strings.Fields("bescom " + tc.args)
			if code := RunMainApp(app, args...); code != 1 {
				t.Fatalf("exit code = %d, want 1", code)
			}
			if out.Len() != 0 {
				t.Errorf("unexpected stdout %q", out.String())
			}
			if got := diagnostics.String(); !strings.Contains(got, tc.want) || strings.Count(got, "\n") != 1 || !strings.HasSuffix(got, "\n") {
				t.Errorf("stderr = %q, want one line containing %q", got, tc.want)
			}
		})
	}
}
