// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// Adapted from Gitea modules/web/routing/context.go at fab4e500.
// See ../../log/LICENSE.gitea.

package routing

import (
	"context"
	"time"

	"github.com/datvtph41107/bescom/modules/util"
)

type contextKeyType struct{}

// WithRequestRecord starts a fresh record at the ingress boundary.
func WithRequestRecord(ctx context.Context, method ...string) context.Context {
	return WithHTTPRecord(ctx, util.OptionalArg(method), "", "")
}

// WithHTTPRecord copies immutable request metadata before the manager sees it.
// path is an allowlisted display path, never a raw request URI.
func WithHTTPRecord(ctx context.Context, method, path, remoteAddr string) context.Context {
	return context.WithValue(ctx, contextKeyType{}, &requestRecord{
		startTime: time.Now(), method: method, path: path, remoteAddr: remoteAddr,
	})
}

func getRequestRecord(ctx context.Context) *requestRecord {
	record, _ := ctx.Value(contextKeyType{}).(*requestRecord)
	return record
}

// RecordRoutePattern accepts the matched ServeMux pattern, never the raw URL.
func RecordRoutePattern(ctx context.Context, pattern string) {
	if record := getRequestRecord(ctx); record != nil {
		record.lock.Lock()
		record.pattern = pattern
		record.lock.Unlock()
	}
}

// RecordFuncInfo publishes the handler immediately. As in Gitea, ending the
// call leaves the last handler for the completion log. Without a profiling
// span the deferred end callback has no work to do.
func RecordFuncInfo(ctx context.Context, funcInfo *FuncInfo) (end func()) {
	if record := getRequestRecord(ctx); record != nil {
		record.lock.Lock()
		record.funcInfo = funcInfo
		record.lock.Unlock()
	}
	return func() {}
}

// GetRequestRecordInfo copies the metadata under a read lock. Callers format
// and log the snapshot after releasing the lock.
func GetRequestRecordInfo(ctx context.Context) RequestRecordInfo {
	record := getRequestRecord(ctx)
	if record == nil {
		return RequestRecordInfo{}
	}
	return record.snapshot()
}

func (record *requestRecord) snapshot() RequestRecordInfo {
	record.lock.RLock()
	defer record.lock.RUnlock()
	return record.snapshotLocked()
}

// Caller holds at least a read lock.
func (record *requestRecord) snapshotLocked() RequestRecordInfo {
	return RequestRecordInfo{
		RecoveredPanic: record.recoveredPanic,
		Method:         record.method,
		Path:           record.path,
		RemoteAddr:     record.remoteAddr,
		Operation:      record.operation,
		HasRecord:      true,
		StartTime:      record.startTime,
		Pattern:        record.pattern,
		FuncInfo:       record.funcInfo,
		SlowReported:   record.slowDone != nil,
	}
}

// RecordOperation scopes a fixed code label to a synchronous call on the
// request goroutine. Never pass a URL, SQL text or a request value here.
func RecordOperation(ctx context.Context, name string) func() {
	record := getRequestRecord(ctx)
	if record == nil {
		return func() {}
	}
	record.lock.Lock()
	previous := record.operation
	record.operation = name
	record.lock.Unlock()
	return func() {
		record.lock.Lock()
		record.operation = previous
		record.lock.Unlock()
	}
}

// RecordRecoveredPanic lets EndEvent distinguish an inner recovery from
// a normal handler return. The recovery boundary still owns the response.
func RecordRecoveredPanic(ctx context.Context) {
	if record := getRequestRecord(ctx); record != nil {
		record.lock.Lock()
		record.recoveredPanic = true
		record.lock.Unlock()
	}
}
