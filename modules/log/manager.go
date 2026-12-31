package log

import (
	"errors"
	"fmt"
	"sync"
)

// LoggerManager owns the outputs. Named logger pointers can outlive a setup.
type LoggerManager struct {
	defaultLogger LoggerImpl
	mu            sync.Mutex
	loggers       map[string]*LoggerImpl
	writers       map[string]EventWriter
}

func NewManager() *LoggerManager {
	return &LoggerManager{loggers: make(map[string]*LoggerImpl), writers: make(map[string]EventWriter)}
}

// GetLogger accepts stable subsystem names, never request or user data.
func (m *LoggerManager) GetLogger(name string) *LoggerImpl {
	if name == DEFAULT {
		return &m.defaultLogger
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.loggers[name] == nil {
		m.loggers[name] = new(LoggerImpl)
	}
	return m.loggers[name]
}

// GetSharedWriter looks up an output opened during serial startup.
func (m *LoggerManager) GetSharedWriter(name string) (EventWriter, bool) {
	w, ok := m.writers[name]
	return w, ok
}

// NewSharedWriter registers a writer only after opening it successfully.
// Writer registration and shutdown are serialized by the application.
func (m *LoggerManager) NewSharedWriter(name string, mode WriterMode, option WriterOption) (EventWriter, error) {
	if _, exists := m.writers[name]; exists {
		return EventWriter{}, fmt.Errorf("log writer %q already registered", name)
	}
	if option == nil {
		return EventWriter{}, fmt.Errorf("missing option for log writer %q", name)
	}
	w, err := option.open(name, mode)
	if err != nil {
		return EventWriter{}, err
	}
	m.writers[name] = w
	return w, nil
}

// Close detaches outputs from retained loggers. Stop producers first, since
// an event already being dispatched can still reference the previous output.
func (m *LoggerManager) Close() error {
	m.mu.Lock()
	m.defaultLogger.ReplaceAllWriters()
	for _, logger := range m.loggers {
		logger.ReplaceAllWriters()
	}
	writers := m.writers
	m.writers = make(map[string]EventWriter)
	m.mu.Unlock()

	var errs []error
	for name, writer := range writers {
		if err := writer.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close log writer %q: %w", name, err))
		}
	}
	return errors.Join(errs...)
}
