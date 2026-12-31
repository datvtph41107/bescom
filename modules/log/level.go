package log

import "strings"

type Level int

const (
	UNDEFINED Level = iota // default
	TRACE
	DEBUG
	INFO
	WARN
	ERROR
	FATAL
	NONE // intent value tắt log
)

// toString[INFO] -> info slog/log log.INFO.string() = info
var toString = map[Level]string{
	UNDEFINED: "undefined",
	TRACE:     "trace",
	DEBUG:     "debug",
	INFO:      "info",
	WARN:      "warn",
	ERROR:     "error",
	FATAL:     "fatal",
	NONE:      "none",
}

var toLevel = map[string]Level{
	"undefined": UNDEFINED,
	"trace":     TRACE,
	"debug":     DEBUG,
	"info":      INFO,
	"warn":      WARN,
	"warning":   WARN,
	"error":     ERROR,
	"fatal":     FATAL,
	"none":      NONE,
}

func (l Level) String() string {
	s, ok := toString[l]
	if ok {
		return s
	}

	return "info"
}

func LevelFromString(level string) Level {
	if l, ok := toLevel[strings.ToLower(level)]; ok && l != UNDEFINED {
		return l
	}

	return NONE
}
