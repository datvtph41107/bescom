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

	lock     sync.RWMutex
	pattern  string
	funcInfo *FuncInfo // shared immutable registration metadata
}

// RequestRecordInfo is a snapshot. Its zero value means there is no record.
type RequestRecordInfo struct {
	HasRecord bool
	StartTime time.Time
	Pattern   string
	FuncInfo  *FuncInfo
}
