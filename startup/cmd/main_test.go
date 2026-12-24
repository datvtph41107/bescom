package cmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestCLI(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "invalid-marker")
	for _, args := range [][]string{
		{"--version"}, {"--help"}, {"--unknown"}, {"webb"}, {"web", "extra"}, {"web", "--unknown"}, {"--env=dev"}, {"--env-file=dev.env"}, {"--config="},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			app := NewMainApp(AppVersion{Version: "test", Extra: " build"})
			var out, diag bytes.Buffer
			app.Writer, app.ErrWriter = &out, &diag
			app.Commands[0].Before = func(ctx context.Context, _ *cli.Command) (context.Context, error) {
				t.Fatal("invalid input reached Before")
				return ctx, nil
			}
			code := RunMainApp(app, append([]string{"bescom"}, args...)...)
			t.Logf("exit=%d stdout=%q stderr=%q", code, out.String(), diag.String())
			if args[0] == "--version" {
				if code != 0 || out.String() != "bescom version test build\n" || diag.Len() != 0 {
					t.Fatal("unexpected version output")
				}
				return
			}
			if code != 2 || out.Len() != 0 || !strings.HasPrefix(diag.String(), "incorrect usage:") || strings.Count(diag.String(), "\n") != 1 {
				t.Fatal("expected a single CLI diagnostic")
			}
		})
	}
}

func TestUsageErrorKeepsCause(t *testing.T) {
	cause := errors.New("parse")
	err := onUsageError(t.Context(), NewMainApp(AppVersion{}), cause, false)
	if !errors.Is(err, ErrUsage) || !errors.Is(err, cause) {
		t.Fatal(err)
	}
}

func TestRunMainAppCleanup(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code int
	}{{nil, 0}, {errors.New("startup failed"), 1}, {ErrLogDrainTimeout, 1}, {errors.Join(errors.New("serve"), ErrLogDrainTimeout), 1}} {
		var ctx context.Context
		cleaned := false
		app := NewMainApp(AppVersion{})
		web := app.Commands[0]
		web.Before = nil

		web.Action = func(c context.Context, _ *cli.Command) error {
			ctx = c
			defer func() { cleaned = true }()
			return tc.err
		}
		code := RunMainApp(app, "bescom")
		if code != tc.code || !cleaned || ctx.Err() != context.Canceled {
			t.Fatalf("error=%v code=%d cleanup=%t", tc.err, code, cleaned)
		}
	}
}
