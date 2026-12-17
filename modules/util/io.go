// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// See ../log/LICENSE.gitea.

package util

import "io"

// NopCloser forwards writes to a borrowed writer without closing it.
type NopCloser struct {
	io.Writer
}

var _ io.WriteCloser = NopCloser{}

func (NopCloser) Close() error { return nil }
