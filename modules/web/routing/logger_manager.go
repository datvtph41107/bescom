// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// Adapted from Gitea modules/web/routing/logger_manager.go at fab4e500.
// See ../../log/LICENSE.gitea.

package routing

import (
	"context"
	"sync"
	"time"
)

// LoggerRequestManager belongs to one router logger. Its zero value is ready
// for use. Do not copy it after first use.
type LoggerRequestManager struct {
	reqRecords sync.Map // server-generated request ID -> *requestRecord
}

// Track registers the current record. Defer the returned function at ingress.
// The request goroutine retains ownership of panic handling and end logging.
func (m *LoggerRequestManager) Track(ctx context.Context, requestID string) func() {
	return m.register(ctx, requestID).finish
}

// A value receiver binds cleanup to this exact registration. Keeping Track
// small lets the compiler inline it at ingress and keep the callback local.
// The zero value is a no-op for missing records or empty request IDs.
type trackedRequest struct {
	manager *LoggerRequestManager
	id      string
	record  *requestRecord
}

func (m *LoggerRequestManager) register(ctx context.Context, id string) trackedRequest {
	record := getRequestRecord(ctx)
	if record == nil || id == "" {
		return trackedRequest{}
	}
	m.reqRecords.Store(id, record)
	return trackedRequest{manager: m, id: id, record: record}
}

func (r trackedRequest) finish() {
	record := r.record
	if record == nil {
		return
	}
	// A late cleanup must not remove a newer record under the same ID.
	if r.manager.reqRecords.CompareAndDelete(r.id, record) {
		return
	}
	// If the detector won, let it submit the warning before ingress logs
	// completion. Neither formatting nor waiting holds the metadata lock.
	record.lock.RLock()
	done := record.slowDone
	record.lock.RUnlock()
	if done != nil {
		<-done
	}
}

// Range visits tracked requests. Each record is copied under its own lock,
// released before visit. The entire traversal is not a point-in-time snapshot.
func (m *LoggerRequestManager) Range(visit func(string, RequestRecordInfo) bool) {
	m.reqRecords.Range(func(key, value any) bool {
		return visit(key.(string), value.(*requestRecord).snapshot())
	})
}

// StartSlowQueryDetector runs one scan per second until the server context
// ends. The owner calls the returned stop function to cancel and join it.
// report must submit the warning synchronously and must not wait for the handler.
func (m *LoggerRequestManager) StartSlowQueryDetector(
	parent context.Context,
	threshold time.Duration,
	report func(string, RequestRecordInfo, time.Duration),
) func() {
	if threshold <= 0 || parent.Err() != nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				now := time.Now()
				m.reqRecords.Range(func(key, value any) bool {
					if ctx.Err() != nil {
						return false
					}
					record := value.(*requestRecord)
					elapsed := now.Sub(record.startTime)
					if elapsed >= threshold {
						m.reportSlow(key.(string), record, elapsed, report)
					}
					return true
				})
			}
		}
	}()
	return func() {
		cancel()
		<-done
	}
}

func (m *LoggerRequestManager) reportSlow(
	id string, record *requestRecord, elapsed time.Duration,
	report func(string, RequestRecordInfo, time.Duration),
) {
	// Range can still yield a request that finished or was replaced. Claim
	// the exact entry and publish the completion channel under the same lock.
	record.lock.Lock()
	if !m.reqRecords.CompareAndDelete(id, record) {
		record.lock.Unlock()
		return
	}
	done := make(chan struct{})
	record.slowDone = done
	// Capture handler metadata now. Session validation may finish before printing.
	info := record.snapshotLocked()
	record.lock.Unlock()

	defer close(done)
	report(id, info, elapsed)
}
