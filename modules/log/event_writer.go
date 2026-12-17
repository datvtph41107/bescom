package log

// WriterMode contains the options used by the synchronous text writer.
type WriterMode struct {
	Level           Level
	Prefix          string
	Colorize        bool
	Flags           Flags
	StacktraceLevel Level
}
