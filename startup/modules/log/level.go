package log

type Level int

const (
	UNDEFINED Level = iota
	TRACE
	DEBUG
	INFO
	WARN
	ERROR
	FATAL
	NONE
	CRITICAL = ERROR
)

var labels = [...]string{
	"undefined",
	"trace",
	"debug",
	"info",
	"warn",
	"error",
	"fatal",
	"none",
}

func (level Level) String() string {
	if level < UNDEFINED || level > NONE {
		return "info"
	}
	return labels[level]
}

// ColorAttributes returns the console style used for a level and its router label.
func (level Level) ColorAttributes() []ColorAttribute {
	switch level {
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
	default:
		return []ColorAttribute{Reset}
	}
}
