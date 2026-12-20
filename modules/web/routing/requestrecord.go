// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// Adapted from Gitea modules/web/routing/requestrecord.go at fab4e500.
// See ../../log/LICENSE.gitea.

package routing

import (
	"sync"
	"time"
)

// A request owns one record shared by its derived contexts. Only the
// request goroutine may inspect the HTTP writer or recover a panic.
type requestRecord struct {
	startTime time.Time // immutable after publication

	method, path, remoteAddr string // immutable, copied at ingress

	lock           sync.RWMutex
	recoveredPanic bool   // inner recovery boundary, never the panic payload
	operation      string // fixed diagnostic label during a blocking call
	pattern        string
	funcInfo       *FuncInfo     // shared immutable registration metadata
	slowDone       chan struct{} // set only when a detector claims this record
}

// RequestRecordInfo is a snapshot. Its zero value means there is no record.
type RequestRecordInfo struct {
	HasRecord        bool
	RecoveredPanic   bool
	Method           string
	Path, RemoteAddr string
	Operation        string
	StartTime        time.Time
	Pattern          string
	FuncInfo         *FuncInfo
	SlowReported     bool // a slow notification was claimed, not a delivery receipt
}
