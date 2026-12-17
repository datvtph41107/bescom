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
