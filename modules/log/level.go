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

func (l Level) colors() []ColorAttribute {
	switch l {
	case TRACE:
		return []ColorAttribute{Bold, FgCyan}
	case DEBUG:
		return []ColorAttribute{Bold, FgBlue}
	case INFO:
		return []ColorAttribute{Bold, FgGreen}
	case WARN:
		return []ColorAttribute{Bold, FgYellow}
	case ERROR:
		return []ColorAttribute{Bold, FgRed}
	case FATAL:
		return []ColorAttribute{Bold, BgRed}
	}
	return []ColorAttribute{Bold}
}

func LevelFromString(level string) Level {
	if l, ok := toLevel[strings.ToLower(level)]; ok && l != UNDEFINED {
		return l
	}

	return NONE
}
