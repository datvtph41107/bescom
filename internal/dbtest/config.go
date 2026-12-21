// Package dbtest provides common PostgreSQL test configuration.
package dbtest

import (
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/util"
)

// Opt in with a disposable PostgreSQL database. All fixtures are session-local.
// A one-connection pool keeps the same temporary tables across transactions.
func URL(t testing.TB) string {
	t.Helper()
	raw := os.Getenv("BESCOM_TEST_POSTGRES_URL")
	if raw == "" {
		t.Skip("set BESCOM_TEST_POSTGRES_URL for the PostgreSQL integration test")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatal("invalid test PostgreSQL URL")
	}
	params := u.Query()
	params.Set("pool_max_conns", "1")
	params.Set("search_path", "pg_temp,pg_catalog")
	u.RawQuery = params.Encode()
	return u.String()
}

func LoggerConfig(t *testing.T, out *bytes.Buffer, level string, threshold time.Duration) (setting.DatabaseLogConfig, func() bool) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.ini")
	if err := os.WriteFile(path, []byte("[log]\nlogger.router.MODE=\nlogger.db.MODE=console\n[log.db]\nLEVEL="+level+"\nSLOW_THRESHOLD="+threshold.String()+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := setting.LoadLogConfig(path, log.ERROR)
	if err != nil || cfg.Database.Writer == nil || cfg.Database.SlowThreshold != threshold {
		t.Fatal("missing db logging", err)
	}
	cfg.Database.Writer.Base().OutputWriteCloser = util.NopCloser{Writer: out}
	stop := log.StartDefault(log.NewEventWriterConsole("default", log.WriterMode{Level: log.ERROR, WriterOption: log.WriterConsoleOption{Stderr: true}}))
	t.Cleanup(func() { stop() })
	return cfg.Database, stop
}
