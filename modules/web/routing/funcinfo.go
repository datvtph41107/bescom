// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT
// Adapted from Gitea modules/web/routing/funcinfo.go at fab4e500.
// See ../../log/LICENSE.gitea.

// Package routing provides handler metadata for router logging.
package routing

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"sync"
)

// FuncInfo describes a function declaration. Cached values are immutable.
type FuncInfo struct {
	file      string
	shortFile string
	line      int
	name      string
	shortName string
}

func (info *FuncInfo) String() string {
	if info == nil {
		return "unknown-handler"
	}
	return fmt.Sprintf("%s:%d(%s)", info.shortFile, info.line, info.shortName)
}

// Include the PC so two handlers can safely share a display name.
type funcInfoKey struct {
	pc           uintptr
	friendlyName string
}

var (
	funcInfoMap   = make(map[funcInfoKey]*FuncInfo)
	funcInfoMapMu sync.RWMutex
)

// GetFuncInfo resolves a handler at registration. Pass a method expression
// for the declaration, since a bound method can point at a compiler wrapper.
// Use only static handler names here. The cache lives for the process lifetime.
func GetFuncInfo(fn any, friendlyName ...string) *FuncInfo {
	v := reflect.ValueOf(fn)
	if v.Kind() != reflect.Func || v.IsNil() {
		return nil
	}
	key := funcInfoKey{pc: v.Pointer()}
	if len(friendlyName) == 1 {
		key.friendlyName = friendlyName[0]
	}

	funcInfoMapMu.RLock()
	info := funcInfoMap[key]
	funcInfoMapMu.RUnlock()
	if info != nil {
		return info
	}

	funcInfoMapMu.Lock()
	defer funcInfoMapMu.Unlock()
	if info = funcInfoMap[key]; info != nil {
		return info
	}

	base := funcInfoKey{pc: key.pc}
	info = funcInfoMap[base]
	if info == nil {
		f := runtime.FuncForPC(key.pc)
		if f == nil {
			return nil
		}
		info = convertToFuncInfo(f)
		funcInfoMap[base] = info
	}
	if key.friendlyName != "" {
		named := *info
		named.shortName = key.friendlyName
		info = &named
		funcInfoMap[key] = info
	}
	return info
}

func convertToFuncInfo(f *runtime.Func) *FuncInfo {
	file, line := f.FileLine(f.Entry())
	file = strings.ReplaceAll(file, "\\", "/")
	name := f.Name()
	shortName := name[strings.LastIndexByte(name, '/')+1:]
	return &FuncInfo{
		file:      file,
		shortFile: shortenFilename(file, name),
		line:      line,
		name:      name,
		shortName: trimAnonymousFunctionSuffix(shortName),
	}
}

// Keep the final directory and file, as in Gitea's router output.
func shortenFilename(filename, fallback string) string {
	if filename == "" {
		return fallback
	}
	if dir, _, ok := strings.CutLast(filename, "/"); ok {
		return filename[strings.LastIndexByte(dir, '/')+1:]
	}
	return filename
}

func trimAnonymousFunctionSuffix(name string) string {
	i := strings.LastIndex(name, ".func")
	if i < 0 || i+len(".func") == len(name) {
		return name
	}
	for _, c := range name[i+len(".func"):] {
		if c < '0' || c > '9' {
			return name
		}
	}
	return name[:i]
}
