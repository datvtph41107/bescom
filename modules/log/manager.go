// Named logger lookup adapted from Gitea modules/log/manager.go. See LICENSE.gitea.
// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package log

import (
	"context"
	"sync"
	"sync/atomic"
)

const DEFAULT = "default"

// LoggerManager owns named loggers for one application run. Construct it
// with NewManager. Each LoggerImpl owns its private writers.
type LoggerManager struct {
	ctx    context.Context
	cancel context.CancelFunc

	mu            sync.Mutex
	loggers       map[string]*LoggerImpl // nil after shutdown starts
	defaultLogger atomic.Pointer[LoggerImpl]
	closeOnce     sync.Once
	drained       bool // read only after closeOnce.Do returns
}

func NewManager() *LoggerManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &LoggerManager{
		ctx: ctx, cancel: cancel,
		loggers: make(map[string]*LoggerImpl),
	}
}

// GetLogger returns one instance per stable application name.
// A new logger has level NONE. Attach writers before logging.
// Do not use request data as a name. After Close, GetLogger returns nil.
func (m *LoggerManager) GetLogger(name string) *LoggerImpl {
	if name == DEFAULT {
		if logger := m.defaultLogger.Load(); logger != nil {
			return logger
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.loggers == nil {
		return nil
	}
	if logger := m.loggers[name]; logger != nil {
		return logger
	}

	logger := NewLoggerWithWriters(m.ctx, name)
	m.loggers[name] = logger
	if name == DEFAULT {
		m.defaultLogger.Store(logger)
	}
	return logger
}

// Close stops creation and drains private writers concurrently. Stop
// producers first. LoggerImpl's existing drain timeout still applies.
// It returns false if any logger recorded a drain timeout.
func (m *LoggerManager) Close() bool {
	m.closeOnce.Do(func() {
		m.mu.Lock()
		loggers := m.loggers
		m.loggers = nil
		m.defaultLogger.Store(nil)
		m.mu.Unlock()

		var wg sync.WaitGroup
		for _, logger := range loggers {
			wg.Go(logger.Close)
		}
		wg.Wait()
		m.cancel()
		m.drained = true
		for _, logger := range loggers {
			if logger.DrainTimeouts() != 0 {
				m.drained = false
				break
			}
		}
	})
	return m.drained
}
