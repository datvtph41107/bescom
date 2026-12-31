package log

import (
	"os"
	"sync"
)

type WriterFileOption struct{ FileName string }

func (opt WriterFileOption) open(name string, mode WriterMode) (EventWriter, error) {
	return NewEventWriterFile(name, mode, opt.FileName)
}

// NewEventWriterFile opens an append-only log in an existing directory.
func NewEventWriterFile(name string, mode WriterMode, filename string) (EventWriter, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return EventWriter{}, err
	}

	return EventWriter{
		Name:        name,
		Mode:        mode,
		Output:      file,
		closeOutput: sync.OnceValue(file.Close),
	}, nil
}
