package setting

import "time"

// Set by main.init before command dispatch. Treat as read-only afterwards.
var (
	AppVer       string
	AppBuiltWith string
	AppStartTime time.Time
)
