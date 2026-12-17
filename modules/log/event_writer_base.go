// Adapted from Gitea modules/log/event_writer_base.go. See LICENSE.gitea.
// Copyright 2023 The Gitea Authors
// SPDX-License-Identifier: MIT

package log

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"sync/atomic"
)

// EventWriterBase exposes the writer's settings and worker loop.
type EventWriterBase interface {
	Base() *EventWriterBaseImpl
	GetWriterType() string
	GetWriterName() string
	GetLevel() Level
	Run(ctx context.Context)
}

// EventWriterBaseImpl owns its output. Configure it before starting Run.
// The dispatch owner must stop all senders before closing Queue.
type EventWriterBaseImpl struct {
	writerType string

	Name  string
	Mode  *WriterMode
	Queue chan *EventFormatted

	FormatMessage     EventFormatter
	OutputWriteCloser io.WriteCloser

	claimed       atomic.Bool
	stopped       chan struct{}
	dropped       atomic.Uint64
	writeFailures atomic.Uint64
	usesStderr    bool
}

var _ EventWriterBase = (*EventWriterBaseImpl)(nil)
var _ EventWriter = (*EventWriterBaseImpl)(nil)

// NewEventWriterBase prepares a queue without starting a goroutine.
// The concrete writer supplies OutputWriteCloser before calling Run.
func NewEventWriterBase(name, writerType string, mode WriterMode) *EventWriterBaseImpl {
	if mode.BufferLen < 0 {
		FallbackErrorf("log: negative buffer length, using default")
	}
	if mode.BufferLen <= 0 {
		mode.BufferLen = 1000
	}
	if mode.Level == UNDEFINED {
		mode.Level = INFO
	}
	if mode.StacktraceLevel == UNDEFINED {
		mode.StacktraceLevel = NONE
	}

	return &EventWriterBaseImpl{
		writerType:    writerType,
		Name:          name,
		Mode:          &mode,
		Queue:         make(chan *EventFormatted, mode.BufferLen),
		FormatMessage: EventFormatTextMessage,
	}
}

func (b *EventWriterBaseImpl) Base() *EventWriterBaseImpl { return b }
func (b *EventWriterBaseImpl) GetWriterType() string      { return b.writerType }
func (b *EventWriterBaseImpl) GetWriterName() string      { return b.Name }
func (b *EventWriterBaseImpl) GetLevel() Level            { return b.Mode.Level }

// Dropped counts queue overflows, excluding filtered messages and I/O errors.
func (b *EventWriterBaseImpl) Dropped() uint64 { return b.dropped.Load() }

// WriteFailures counts failed events. An error after a partial write is one failure.
// It is independent of queue overflow and shutdown timeouts.
func (b *EventWriterBaseImpl) WriteFailures() uint64 { return b.writeFailures.Load() }

// Guard against a sink that returns fewer bytes without the required error.
// A prefix may already be visible, so never replay the record.
type checkedOutput struct{ io.Writer }

func (w checkedOutput) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if n != len(p) && err == nil {
		err = io.ErrShortWrite
	}
	return n, err
}

// Run must be started once per writer with an application-scoped context.
// Closing Queue drains pending messages. Cancellation may discard them and
// cannot interrupt a blocked Write. Wait for Run to return to observe completion.
func (b *EventWriterBaseImpl) Run(ctx context.Context) {
	if b.OutputWriteCloser == nil {
		FallbackErrorf("log: writer has no output")
		return
	}
	out := checkedOutput{b.OutputWriteCloser}
	defer func() {
		if err := b.OutputWriteCloser.Close(); err != nil {
			FallbackErrorf("log: close failed (%T)", err)
		}
	}()

	// Only the worker reports overload. A slow stderr cannot block dispatch.
	var reported uint64
	reportDrops := func() {
		if total := b.Dropped(); total != reported {
			FallbackErrorf("log: writer %q queue full, dropped %d events", b.Name, total-reported)
			reported = total
		}
	}
	defer reportDrops()

	var filter *regexp.Regexp
	if b.Mode.Expression != "" {
		var err error
		filter, err = regexp.Compile(b.Mode.Expression)
		if err != nil {
			// Match Gitea's behavior. An expression is not a privacy boundary.
			FallbackErrorf("log: invalid expression, filtering disabled")
		}
	}

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-b.Queue:
			if !ok {
				return
			}
			reportDrops()
			if event == nil || event.Origin == nil {
				FallbackErrorf("log: missing event origin")
				continue
			}
			if filter != nil {
				origin := event.Origin
				source := fmt.Sprintf("%s:%d:%s", origin.Filename, origin.Line, origin.Caller)
				if !filter.MatchString(source) && !filter.MatchString(origin.MsgSimpleText) {
					continue
				}
			}

			// Never send output failures back through the logger or echo the payload.
			var err error
			switch msg := event.Msg.(type) {
			case []byte:
				_, err = out.Write(msg)
			case string:
				_, err = io.WriteString(out, msg)
			case io.WriterTo:
				_, err = msg.WriteTo(out)
			default:
				_, err = fmt.Fprint(out, msg)
			}
			if err != nil {
				b.writeFailures.Add(1)
				if !b.usesStderr {
					FallbackErrorf("log: write failed (%T)", err)
				}
			}
		}
	}
}
