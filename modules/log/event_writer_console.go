// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// Adapted from Gitea modules/log/event_writer_console.go. See LICENSE.gitea.

package log

import (
	"os"

	"github.com/datvtph41107/bescom/modules/util"
)

// WriterConsoleOption selects stdout by default, or stderr when Stderr is true.
type WriterConsoleOption struct {
	Stderr bool
}

type eventWriterConsole struct {
	*EventWriterBaseImpl
}

var _ EventWriter = (*eventWriterConsole)(nil)

// NewEventWriterConsole borrows a process stream. The caller supplies a
// WriterConsoleOption value and chooses Colorize for that stream.
func NewEventWriterConsole(name string, mode WriterMode) EventWriter {
	opt := mode.WriterOption.(WriterConsoleOption)
	stream := os.Stdout
	if opt.Stderr {
		stream = os.Stderr
	}

	base := NewEventWriterBase(name, "console", mode)
	base.usesStderr = opt.Stderr
	base.OutputWriteCloser = util.NopCloser{Writer: stream}
	return &eventWriterConsole{EventWriterBaseImpl: base}
}

func init() {
	RegisterEventWriter("console", NewEventWriterConsole)
}
