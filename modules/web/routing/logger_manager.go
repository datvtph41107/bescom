// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// Adapted from Gitea modules/web/routing/logger_manager.go at fab4e500.
// See ../../log/LICENSE.gitea.

package routing

import (
	"context"
	"sync"
)

// LoggerRequestManager belongs to one router logger. Its zero value is ready
// for use. Do not copy it after first use.
type LoggerRequestManager struct {
	reqRecords sync.Map // server-generated request ID -> *requestRecord
}

// Track registers the current record. Defer the returned function at ingress.
// The request goroutine retains ownership of panic handling and end logging.
func (m *LoggerRequestManager) Track(ctx context.Context, requestID string) func() {
	record := getRequestRecord(ctx)
	if record == nil || requestID == "" {
		return func() {}
	}
	return m.handleRequestRecord(requestID, record)
}

func (m *LoggerRequestManager) handleRequestRecord(id string, record *requestRecord) func() {
	m.reqRecords.Store(id, record)
	return func() {
		// A late cleanup must not remove a newer record under the same ID.
		m.reqRecords.CompareAndDelete(id, record)
	}
}

// Range visits tracked requests. Each record is copied under its own lock,
// released before visit. The entire traversal is not a point-in-time snapshot.
func (m *LoggerRequestManager) Range(visit func(string, RequestRecordInfo) bool) {
	m.reqRecords.Range(func(key, value any) bool {
		return visit(key.(string), value.(*requestRecord).snapshot())
	})
}
