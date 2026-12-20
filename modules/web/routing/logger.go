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
		switch trigger {
		case StartEvent:
			if logger.GetLevel() == log.TRACE {
				logger.Log(0, &log.Event{Level: log.TRACE, Caller: caller}, "started method=%s request_id=%s", r.Method, r.ID)
			}
		case StillExecutingEvent:
			route := r.Pattern
			if route == "" {
				route = "unknown"
			}
			var operation string
			if r.Operation != "" {
				operation = " operation=" + r.Operation
			}
			// A nil FuncInfo is expected during session lookup. Do not guess a
			// handler from the URL or read status before the response is complete.
			logger.Log(0, &log.Event{Level: log.WARN, Caller: caller},
				"slow route=%q elapsed=%s method=%s%s request_id=%s @ %s",
				route, r.Elapsed, r.Method, operation, r.ID, r.FuncInfo.String())
		case EndEvent:
			level, action := routerOutcome(r, threshold)
			// FuncInfo.String reports unknown-handler on nil. A matched route
			// alone cannot tell us whether the endpoint ran.
			if action == "completed" && (r.Status == http.StatusInternalServerError ||
				(r.Status == http.StatusOK && r.FuncInfo != nil)) {
				// Use the registered path, never RequestURI. HEAD can match a GET pattern.
				path := r.Pattern
				if _, rest, ok := strings.Cut(path, " "); ok {
					path = rest
				}
				logger.Log(0, &log.Event{Level: level, Caller: caller},
					"router: completed %s %s, %d %s in %.1fms @ %s request_id=%s",
					r.Method, path, r.Status, http.StatusText(r.Status),
					float64(r.Elapsed.Microseconds())/1000, r.FuncInfo.String(), r.ID)
				return
			}
			var writeFailure string
			if r.WriteFailed {
				writeFailure = " write_failed=true"
			}
			var suffix string
			if r.FuncInfo != nil {
				suffix = " @ " + r.FuncInfo.String()
			}
			logger.Log(0, &log.Event{Level: level, Caller: caller},
				"%s method=%s route=%q status=%d aborted=%t%s duration=%s written_bytes=%d request_id=%s%s",
				action, r.Method, r.Pattern, r.Status, r.Aborted, writeFailure, r.Elapsed, r.WrittenBytes, r.ID, suffix)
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
	case r.Status == http.StatusInternalServerError && r.FuncInfo != nil:
		// As in Gitea, a known handler can complete with 500. The application
		// owns the cause. Failed writes, panic and missed slow warnings take precedence.
		return log.INFO, "completed"
	}
	// Keep 500s without handler metadata, failed responses and other 5xx visible.
	if r.Status >= 500 && r.Status < 600 {
		level = log.ERROR
	}
	return level, action
}
