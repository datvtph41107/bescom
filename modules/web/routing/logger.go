// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// Adapted from Gitea modules/web/routing/logger.go at fab4e500.
// See ../../log/LICENSE.gitea.

package routing

import (
	"net/http"
	"strings"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
)

// Event selects the phase of the HTTP request, independently of log level.
type Event uint8

const (
	StartEvent Event = iota
	StillExecutingEvent
	EndEvent
)

// RequestLog contains only values, never a request, writer or session.
// Only ingress supplies the response fields, at EndEvent.
type RequestLog struct {
	RequestRecordInfo
	ID                   string
	Elapsed              time.Duration
	Status, WrittenBytes int
	Aborted              bool
	WriteFailed          bool // observed I/O error, independent of handler panic
}

type Printer func(Event, RequestLog)

var (
	startMessage          = log.NewColoredValue("started  ", log.DEBUG.ColorAttributes()...)
	slowMessage           = log.NewColoredValue("slow     ", log.WARN.ColorAttributes()...)
	failedMessage         = log.NewColoredValue("failed   ", log.WARN.ColorAttributes()...)
	completedMessage      = log.NewColoredValue("completed", log.INFO.ColorAttributes()...)
	unknownHandlerMessage = log.NewColoredValue("completed", log.ERROR.ColorAttributes()...)
)

// LogPrinter binds a router logger once. The detector and ingress can call
// the returned function concurrently with their own independent snapshots.
func LogPrinter(logger *log.LoggerImpl) Printer {
	if logger == nil {
		return nil
	}
	const caller = "HTTPRequest"
	return func(trigger Event, r RequestLog) {
		// Use the current minimum across writers. NONE can mean an empty
		// writer set, so leave its diagnostic to LoggerImpl.Log.
		threshold := logger.GetLevel()
		if trigger == StartEvent && threshold != log.TRACE {
			return
		}
		path := r.Path
		if path == "" {
			path = r.Pattern
			if _, rest, ok := strings.Cut(path, " "); ok {
				path = rest
			}
			if path == "" {
				path = "unmatched"
			}
		}
		addr := r.RemoteAddr
		if addr == "" {
			addr = "unknown"
		}
		// The server ID remains the tracking key. Only Access and the
		// application-side loggers print it.
		switch trigger {
		case StartEvent:
			logger.Log(0, &log.Event{Level: log.TRACE, Caller: caller},
				"router: %s %v %s for %s", startMessage, log.ColoredMethod(r.Method), path, addr)
		case StillExecutingEvent:
			if threshold > log.WARN && threshold != log.NONE {
				return
			}
			logger.Log(0, &log.Event{Level: log.WARN, Caller: caller},
				"router: %s %v %s for %s, elapsed %v @ %s",
				slowMessage, log.ColoredMethod(r.Method), path, addr, log.ColoredTime(r.Elapsed), r.FuncInfo.String())
		case EndEvent:
			level, action := routerOutcome(r)
			// Check the actual outcome before allocating arguments. Log still
			// checks its own writer snapshot if writers change concurrently.
			if threshold > level && threshold != log.NONE {
				return
			}
			if action == "failed" {
				// Keep the panic value and stack out of Router. The recovery
				// boundary owns diagnostics and may already have logged them.
				reason := "recovered"
				if r.Aborted {
					reason = "aborted"
				}
				logger.Log(0, &log.Event{Level: level, Caller: caller},
					"router: %s %v %s for %s, panic in %v @ %s, err=%s",
					failedMessage, log.ColoredMethod(r.Method), path, addr, log.ColoredTime(r.Elapsed), r.FuncInfo.String(), reason)
				return
			}
			message := completedMessage
			if level == log.ERROR {
				message = unknownHandlerMessage
			}
			logger.Log(0, &log.Event{Level: level, Caller: caller},
				"router: %s %v %s for %s, %v %v in %v @ %s",
				message, log.ColoredMethod(r.Method), path, addr,
				log.ColoredStatus(r.Status), log.ColoredStatus(r.Status, http.StatusText(r.Status)),
				log.ColoredTime(r.Elapsed), r.FuncInfo.String())
		}
	}
}

// Ingress sets Aborted only when recover sees a panic, including
// http.ErrAbortHandler. A normal return cannot guarantee delivery to a client.
func routerOutcome(r RequestLog) (log.Level, string) {
	if r.Aborted || r.RecoveredPanic {
		return log.WARN, "failed"
	}
	// Only the detector emits slow warnings while a request is running.
	// EndEvent reports elapsed time even when the request ended between scans.
	if r.FuncInfo == nil {
		return log.ERROR, "completed"
	}
	return log.INFO, "completed"
}
