package log

import "os"

var defaultLogger = NewLoggerWithWriters(
	EventWriter{
		Name: "console",
		Mode: WriterMode{
			Level: INFO,
		},
		Output: os.Stderr,
	},
)

func InitDefault(writers ...EventWriter) {
	defaultLogger = NewLoggerWithWriters(writers...)
}

func GetLevel() Level {
	return defaultLogger.GetLevel()
}

func Log(skip int, level Level, format string, v ...any) {
	defaultLogger.Log(skip+1, level, format, v...)
}

func Trace(format string, v ...any) {
	Log(1, TRACE, format, v...)
}

func Debug(format string, v ...any) {
	Log(1, DEBUG, format, v...)
}

func Info(format string, v ...any) {
	Log(1, INFO, format, v...)
}

func Warn(format string, v ...any) {
	Log(1, WARN, format, v...)
}

func Error(format string, v ...any) {
	Log(1, ERROR, format, v...)
}

func ErrorWithSkip(skip int, format string, v ...any) {
	Log(skip+1, ERROR, format, v...)
}
