// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// Adapted from Gitea modules/web/routing/context.go at fab4e500.
// See ../../log/LICENSE.gitea.

package routing

import (
	"context"
	"time"
)

type contextKeyType struct{}

// WithRequestRecord starts a fresh record at the ingress boundary.
func WithRequestRecord(ctx context.Context) context.Context {
	return context.WithValue(ctx, contextKeyType{}, &requestRecord{startTime: time.Now()})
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
	return RequestRecordInfo{
		HasRecord:    true,
		StartTime:    record.startTime,
		Pattern:      record.pattern,
		FuncInfo:     record.funcInfo,
		SlowReported: record.slowDone != nil,
	}
}
