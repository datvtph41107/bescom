package log

const DEFAULT = "default"

var manager = NewManager()

func init() {
	GetLogger(DEFAULT).ReplaceAllWriters(NewEventWriterConsole("console", WriterMode{Level: INFO, Colorize: CanColorStderr}))
}

func GetManager() *LoggerManager {
	return manager
}

func GetLogger(name string) *LoggerImpl {
	return GetManager().GetLogger(name)
}

func GetLevel() Level {
	return GetLogger(DEFAULT).GetLevel()
}

func Log(skip int, level Level, format string, v ...any) {
	GetLogger(DEFAULT).Log(skip+1, Event{Level: level}, format, v...)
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
