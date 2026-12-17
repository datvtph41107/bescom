package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
)

func TestLogLevelEnv(t *testing.T) {
	t.Setenv("LOG_LEVEL", "")
	if err := os.Unsetenv("LOG_LEVEL"); err != nil {
		t.Fatal(err)
	}
	if got, err := logLevelEnv(); err != nil || got != log.INFO {
		t.Fatalf("unset: got %v, %v", got, err)
	}

	for _, tc := range []struct {
		value string
		want  log.Level
	}{
		{"trace", log.TRACE}, {" Debug ", log.DEBUG}, {"info", log.INFO},
		{"WARN", log.WARN}, {"warning", log.WARN}, {"error", log.ERROR},
		{"", log.UNDEFINED}, {" ", log.UNDEFINED}, {"none", log.UNDEFINED},
		{"fatal", log.UNDEFINED}, {"undefined", log.UNDEFINED}, {"invalid-marker", log.UNDEFINED},
	} {
		t.Setenv("LOG_LEVEL", tc.value)
		got, err := logLevelEnv()
		if got != tc.want || (err != nil) != (tc.want == log.UNDEFINED) {
			t.Fatalf("LOG_LEVEL %q: got %v, %v", tc.value, got, err)
		}
	}
}

// Run the real startup path in an isolated process. An invalid DSN stops
// execution before any database connection, regardless of the developer's .env.
func TestStartupLogLevel(t *testing.T) {
	if os.Getenv("BESCOM_LOG_TEST_CHILD") == "1" && os.Getenv("DATABASE_URL") == "postgres://%zz" {
		os.Args = os.Args[:1]
		main()
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, file, env string
		debug, invalid  bool
	}{
		{name: "unset"},
		{name: "dotenv", file: "LOG_LEVEL=debug\n", debug: true},
		{name: "process wins", file: "LOG_LEVEL=debug\n", env: "LOG_LEVEL=error"},
		{name: "explicit empty", file: "LOG_LEVEL=debug\n", env: "LOG_LEVEL=", invalid: true},
		{name: "invalid", env: "LOG_LEVEL=invalid-marker", invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(exe, "-test.run=^TestStartupLogLevel$")
			cmd.Dir = t.TempDir()
			if tc.file != "" {
				if err := os.WriteFile(cmd.Dir+"/.env", []byte(tc.file), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cmd.Env = []string{
				"BESCOM_LOG_TEST_CHILD=1", "APP_ENV=local", "DATABASE_URL=postgres://%zz",
				"SMTP_HOST=127.0.0.1", "SMTP_PORT=2525", "SMTP_TLS_MODE=none", "SMTP_FROM=check@example.invalid",
				"AUTH_OTP_KEY=" + strings.Repeat("00", 32),
			}
			if tc.env != "" {
				cmd.Env = append(cmd.Env, tc.env)
			}
			stdout, err := cmd.Output()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(stdout) != 0 {
				t.Fatalf("unexpected exit or stdout: %v", err)
			}
			stderr := string(exit.Stderr)
			want := "open database: invalid DATABASE_URL"
			if tc.invalid {
				want = "load config: LOG_LEVEL must be"
			}
			if !strings.Contains(stderr, "[E] application failed: "+want) ||
				strings.Contains(stderr, "invalid-marker") ||
				strings.Contains(stderr, "[D] Opening PostgreSQL connection pool") != tc.debug {
				t.Fatalf("unexpected startup output %q", stderr)
			}
		})
	}
}
