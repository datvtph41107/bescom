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
	WriteFailed          bool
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
				// Keep partial writes distinguishable from completed responses.
				logger.Log(0, &log.Event{Level: level, Caller: caller},
					"router: failed    %s %s for %s, status=%d aborted=%t write_failed=%t written_bytes=%d in %.1fms @ %s",
					r.Method, path, addr, r.Status, r.Aborted, r.WriteFailed, r.WrittenBytes, ms, r.FuncInfo.String())
				return
			}
			logger.Log(0, &log.Event{Level: level, Caller: caller},
				"router: %s %s %s for %s, %d %s in %.1fms @ %s",
				action, r.Method, path, addr, r.Status, http.StatusText(r.Status), ms, r.FuncInfo.String())
		}
	}
}

// A write can fail after status was committed, without any panic.
// A complete 5xx response still counts as completed.
func routerOutcome(r RequestLog, threshold time.Duration) (log.Level, string) {
	level, action := log.INFO, "completed"
	switch {
	case r.Aborted || r.RecoveredPanic || r.WriteFailed:
		level, action = log.WARN, "failed"
	case !r.SlowReported && threshold > 0 && r.Elapsed >= threshold:
		level, action = log.WARN, "slow_completed"
	case r.FuncInfo == nil:
		// As in Gitea, every completed request without handler metadata
		// is an error in routing diagnostics, independent of HTTP status.
		return log.ERROR, "completed"
	case r.Status == http.StatusInternalServerError:
		// The application owns the cause of a known handler's completed 500.
		return log.INFO, "completed"
	}
	// Preserve the existing severity of failed, slow and other 5xx responses.
	if r.Status >= 500 && r.Status < 600 {
		level = log.ERROR
	}
	return level, action
}
