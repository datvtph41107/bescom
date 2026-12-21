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

// LogPrinter binds a router logger once. The detector and ingress can call
// the returned function concurrently with their own independent snapshots.
func LogPrinter(logger *log.LoggerImpl, threshold time.Duration) Printer {
	if logger == nil {
		return nil
	}
	const caller = "HTTPRequest"
	return func(trigger Event, r RequestLog) {
		if trigger == StartEvent && logger.GetLevel() != log.TRACE {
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
		ms := float64(r.Elapsed.Microseconds()) / 1000
		switch trigger {
		case StartEvent:
			logger.Log(0, &log.Event{Level: log.TRACE, Caller: caller},
				"router: started   %s %s for %s", r.Method, path, addr)
		case StillExecutingEvent:
			var operation string
			if r.Operation != "" {
				operation = " operation=" + r.Operation
			}
			logger.Log(0, &log.Event{Level: log.WARN, Caller: caller},
				"router: slow      %s %s for %s, elapsed %.1fms @ %s%s", r.Method, path, addr, ms, r.FuncInfo.String(), operation)
		case EndEvent:
			level, action := routerOutcome(r, threshold)
			if action == "failed" {
				// Keep the panic value and stack out of Router. The recovery
				// boundary owns diagnostics and may already have logged them.
				reason := "recovered"
				if r.Aborted {
					reason = "aborted"
				}
				logger.Log(0, &log.Event{Level: level, Caller: caller},
					"router: failed    %s %s for %s, panic in %.1fms @ %s, err=%s",
					r.Method, path, addr, ms, r.FuncInfo.String(), reason)
				return
			}
			logger.Log(0, &log.Event{Level: level, Caller: caller},
				"router: %s %s %s for %s, %d %s in %.1fms @ %s",
				action, r.Method, path, addr, r.Status, http.StatusText(r.Status), ms, r.FuncInfo.String())
		}
	}
}

// Ingress sets Aborted only when recover sees a panic, including
// http.ErrAbortHandler. A normal return cannot guarantee delivery to a client.
func routerOutcome(r RequestLog, threshold time.Duration) (log.Level, string) {
	if r.Aborted || r.RecoveredPanic {
		return log.WARN, "failed"
	}
	if !r.SlowReported && threshold > 0 && r.Elapsed >= threshold {
		if r.Status >= 500 && r.Status < 600 {
			return log.ERROR, "slow_completed"
		}
		return log.WARN, "slow_completed"
	}
	if r.FuncInfo == nil {
		return log.ERROR, "completed"
	}
	return log.INFO, "completed"
}
