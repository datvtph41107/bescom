// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// Adapted from Gitea modules/log/event_writer.go. See LICENSE.gitea.

package log

import "fmt"

// EventWriter is the contract shared by all writer implementations.
type EventWriter interface {
	EventWriterBase
}

// WriterMode contains common configuration for event writers.
// WriterOption holds writer-specific options passed by value.
type WriterMode struct {
	// BufferLen is the shared queue budget. Mixed-level writers reserve
	// additional space for bursts of ERROR and above.
	BufferLen int

	// PrioritizeErrors allows ERROR and higher to pass pending lower levels.
	// FIFO is preserved within each group.
	PrioritizeErrors bool

	Level    Level
	Prefix   string
	Colorize bool
	Flags    Flags

	Expression string

	StacktraceLevel Level

	WriterOption any
}

// EventWriterProvider builds an unstarted writer from its configuration.
type EventWriterProvider func(writerName string, writerMode WriterMode) EventWriter

var eventWriterProviders = map[string]EventWriterProvider{}

// RegisterEventWriter is for package initialization only, before concurrent reads.
func RegisterEventWriter(writerType string, provider EventWriterProvider) {
	eventWriterProviders[writerType] = provider
}

func HasEventWriter(writerType string) bool {
	_, ok := eventWriterProviders[writerType]
	return ok
}

// NewEventWriter requires the option value expected by the registered provider.
func NewEventWriter(name, writerType string, mode WriterMode) (EventWriter, error) {
	provider, ok := eventWriterProviders[writerType]
	if !ok {
		return nil, fmt.Errorf("unknown event writer type %q for writer %q", writerType, name)
	}
	return provider(name, mode), nil
}
