package setting

import (
	"io"
	"testing"

	"github.com/datvtph41107/bescom/modules/log"
	"gopkg.in/ini.v1"
)

// Excludes INI parsing, includes constructing the manager and closing its writers.
func BenchmarkLogStartup(b *testing.B) {
	b.Chdir(b.TempDir())
	for _, tc := range []struct{ name, raw string }{
		{"console", "[log]\nMODE=console"},
		{"shared", "[log]\nMODE=console\nlogger.router.MODE=console,debug-file\nlogger.database.MODE=console,database-file,debug-file\n[log.debug-file]\nTYPE=file\nFILE_NAME=debug.log\nLEVEL=Debug\n[log.database-file]\nTYPE=file\nFILE_NAME=database.log\nLEVEL=Debug"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			cfg, err := ini.Load([]byte(tc.raw))
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				m := log.NewManager()
				if err := initManagedLoggers(m, cfg); err != nil {
					b.Fatal(err)
				}
				if err := m.Close(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// Measure the steady-state path separately from startup and disk I/O.
func BenchmarkLogEvent(b *testing.B) {
	l := log.NewLoggerWithWriters(log.EventWriter{Output: io.Discard, Mode: log.WriterMode{Level: log.INFO}})
	b.ReportAllocs()
	for b.Loop() {
		l.Info("request %d", 42)
	}
}
