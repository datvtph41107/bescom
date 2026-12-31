package log

import "io"

type WriterMode struct {
	Level    Level
	Colorize bool
}

// WriterOption identifies the output type and knows how to open it.
// The INI type string is resolved before the option reaches the manager.
type WriterOption interface {
	open(name string, mode WriterMode) (EventWriter, error)
}

// EventWriter copies share their output. Treat the fields as immutable after setup.
type EventWriter struct {
	Name        string
	Mode        WriterMode
	Output      io.Writer
	closeOutput func() error
}

// Close releases only resources opened by the writer. The owner calls Close
// after all loggers have stopped writing. Copies share the first close result.
func (w EventWriter) Close() error {
	if w.closeOutput == nil {
		return nil
	}
	return w.closeOutput()
}
