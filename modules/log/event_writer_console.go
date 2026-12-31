package log

import "os"

type WriterConsoleOption struct{}

func (opt WriterConsoleOption) open(name string, mode WriterMode) (EventWriter, error) {
	return NewEventWriterConsole(name, mode), nil
}

// NewEventWriterConsole borrows stderr from the process.
func NewEventWriterConsole(name string, mode WriterMode) EventWriter {
	return EventWriter{Name: name, Mode: mode, Output: os.Stderr}
}
