package log

import (
	"runtime"
	"strings"
)

// Derive the prefix from the same build as the callers, also with -trimpath.
var projectPackagePrefix string

func init() {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return
	}
	if prefix, found := strings.CutSuffix(file, "modules/log/init.go"); found {
		projectPackagePrefix = prefix
	}
}
