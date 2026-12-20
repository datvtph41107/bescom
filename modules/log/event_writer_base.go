// Adapted from Gitea modules/log/event_writer_base.go. See LICENSE.gitea.
// Copyright 2023 The Gitea Authors
// SPDX-License-Identifier: MIT

package log

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"sync"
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
// Only LoggerImpl may enqueue events on a managed writer.
type EventWriterBaseImpl struct {
	writerType string

	Name  string
	Mode  *WriterMode
	Queue chan *EventFormatted
	// Queue is the sole close signal. Both channels share one admission limit.
	errorQueue chan *EventFormatted

	FormatMessage     EventFormatter
	OutputWriteCloser io.WriteCloser

	// Protect admission and handoff to Write, never the I/O itself.
	drainMu sync.Mutex
	drain   DrainStatus

	claimed       atomic.Bool
	stopped       chan struct{}
	droppedNormal atomic.Uint64
	droppedErrors atomic.Uint64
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

	var errorQueue chan *EventFormatted
	capacity := mode.BufferLen
	if mode.Level < ERROR {
		capacity += min(100, max(1, mode.BufferLen/10))
		if mode.PrioritizeErrors {
			// A burst consisting entirely of errors can use the full budget.
			errorQueue = make(chan *EventFormatted, capacity)
		}
	}
	return &EventWriterBaseImpl{
		writerType:    writerType,
		Name:          name,
		Mode:          &mode,
		Queue:         make(chan *EventFormatted, capacity),
		errorQueue:    errorQueue,
		FormatMessage: EventFormatTextMessage,
	}
}

func (b *EventWriterBaseImpl) Base() *EventWriterBaseImpl { return b }
func (b *EventWriterBaseImpl) GetWriterType() string      { return b.writerType }
func (b *EventWriterBaseImpl) GetWriterName() string      { return b.Name }
func (b *EventWriterBaseImpl) GetLevel() Level            { return b.Mode.Level }

// enqueue runs under the owning logger's exclusive lock. Only the consumer
// can change queue occupancy between the budget check and the send.
func (b *EventWriterBaseImpl) enqueue(event *EventFormatted) {
	high := event.Origin.Level >= ERROR
	queue, limit := b.Queue, b.Mode.BufferLen
	if high {
		limit = cap(b.Queue)
		if b.errorQueue != nil {
			queue = b.errorQueue
		}
	}
	if len(b.Queue)+len(b.errorQueue) < limit {
		b.drainMu.Lock()
		defer b.drainMu.Unlock()
		if b.drain.Stopped {
			return // parent context was cancelled during dispatch
		}
		select {
		case queue <- event:
			b.drain.Pending++
			if high {
				b.drain.PendingErrors++
			}
			return
		default:
		}
	}
	if high {
		b.droppedErrors.Add(1)
	} else {
		b.droppedNormal.Add(1)
	}
}

// DrainStatus describes events accepted by LoggerImpl for one writer.
// Pending includes events awaiting filtering, but excludes InFlight. Once
// Stopped, the remaining Pending events were never passed to the output.
type DrainStatus struct {
	Pending       int
	PendingErrors int   // ERROR or higher, included in Pending
	InFlight      Level // UNDEFINED when no output call is active
	Stopped       bool
}

// DrainStatus returns a consistent snapshot, even if Write is blocked.
// A timeout alone cannot establish the outcome of the in-flight event.
func (b *EventWriterBaseImpl) DrainStatus() DrainStatus {
	b.drainMu.Lock()
	defer b.drainMu.Unlock()
	return b.drain
}

// A filtered event leaves Pending without becoming an output attempt.
func (b *EventWriterBaseImpl) finishPending(level Level, write bool) {
	b.drainMu.Lock()
	if b.claimed.Load() {
		b.drain.Pending--
		if level >= ERROR {
			b.drain.PendingErrors--
		}
	}
	if write {
		b.drain.InFlight = level
	}
	b.drainMu.Unlock()
}

// Dropped counts queue overflows at all levels, excluding filtering and I/O failures.
func (b *EventWriterBaseImpl) Dropped() uint64 {
	return b.droppedNormal.Load() + b.droppedErrors.Load()
}

// DroppedErrors is the subset of Dropped at ERROR or higher.
func (b *EventWriterBaseImpl) DroppedErrors() uint64 { return b.droppedErrors.Load() }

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

// next has a single consumer, so a buffered event cannot disappear after
// the length check. Alternate when both groups are ready to prevent starvation.
func (b *EventWriterBaseImpl) next(ctx context.Context, afterError bool) (*EventFormatted, bool) {
	if b.errorQueue != nil {
		if ctx.Err() != nil {
			return nil, false
		}
		if afterError && len(b.Queue) > 0 {
			return <-b.Queue, true
		}
		if len(b.errorQueue) > 0 {
			return <-b.errorQueue, true
		}
	}
	select {
	case <-ctx.Done():
		return nil, false
	case event := <-b.errorQueue:
		return event, true
	case event, ok := <-b.Queue:
		// The last producer may have queued an error just before retirement.
		// Once Queue closes no more sends to either channel are possible.
		if !ok && len(b.errorQueue) > 0 {
			return <-b.errorQueue, true
		}
		return event, ok
	}
}

// Run must be started once per writer with an application-scoped context.
// Closing Queue drains pending messages. Cancellation may discard them and
// cannot interrupt a blocked Write. Wait for Run to return to observe completion.
func (b *EventWriterBaseImpl) Run(ctx context.Context) {
	defer func() {
		b.drainMu.Lock()
		b.drain.Stopped = true
		b.drainMu.Unlock()
	}()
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
	var reportedNormal, reportedErrors uint64
	reportDrops := func() {
		normal, high := b.droppedNormal.Load(), b.droppedErrors.Load()
		if normal != reportedNormal || high != reportedErrors {
			lostErrors := high - reportedErrors
			FallbackErrorf("log: writer %q queue full, dropped %d events, error_or_higher=%d", b.Name, normal-reportedNormal+lostErrors, lostErrors)
			reportedNormal, reportedErrors = normal, high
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

	var afterError bool
	for {
		event, ok := b.next(ctx, afterError)
		if !ok {
			return
		}
		reportDrops()
		// Cancellation may race a receive or occur during the fallback.
		// Leave this event pending if it never reached the output.
		if ctx.Err() != nil {
			return
		}
		if event == nil || event.Origin == nil {
			FallbackErrorf("log: missing event origin")
			continue
		}
		afterError = event.Origin.Level >= ERROR
		if filter != nil {
			origin := event.Origin
			source := fmt.Sprintf("%s:%d:%s", origin.Filename, origin.Line, origin.Caller)
			if !filter.MatchString(source) && !filter.MatchString(origin.MsgSimpleText) {
				b.finishPending(origin.Level, false)
				continue
			}
		}

		// Never send output failures back through the logger or echo the payload.
		b.finishPending(event.Origin.Level, true)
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
		b.drainMu.Lock()
		b.drain.InFlight = UNDEFINED
		if err != nil {
			b.writeFailures.Add(1)
		}
		b.drainMu.Unlock()
		if err != nil && !b.usesStderr {
			FallbackErrorf("log: write failed (%T)", err)
		}
	}
}
