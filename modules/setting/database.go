package setting

import (
	"time"

	"gopkg.in/ini.v1"
)

// Database is off when URL is empty.
var Database struct {
	URL                string
	QueryTimeout       time.Duration
	LogSQL             bool
	SlowQueryThreshold time.Duration
}

func loadDatabaseFrom(cfg *ini.File) {
	sec := cfg.Section("database")

	Database.URL = sec.Key("URL").String()
	Database.QueryTimeout = sec.Key("QUERY_TIMEOUT").MustDuration(2 * time.Second)
	Database.LogSQL = sec.Key("LOG_SQL").MustBool(false)
	Database.SlowQueryThreshold = sec.Key("SLOW_QUERY_THRESHOLD").MustDuration(time.Second)
}
