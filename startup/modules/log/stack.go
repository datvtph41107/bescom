package log

import (
	"fmt"
	"runtime"
	"strings"
)

// Stack(0) starts at the caller. Collect function names and positions only.
// Avoid dumping argument words, build directories and source file contents.
func Stack(skip int) string {
	const limit = 64
	var pcs [limit + 1]uintptr
	n := runtime.Callers(2+skip, pcs[:])
	if n == 0 {
		return ""
	}
	frames := runtime.CallersFrames(pcs[:n])
	var b strings.Builder
	for i := 0; ; i++ {
		if i == limit {
			b.WriteString("\t... (stack truncated)\n")
			break
		}
		frame, more := frames.Next()
		fmt.Fprintf(&b, "\t%s:%d %s\n", sourceFile(frame.File), frame.Line, frame.Function)
		if !more {
			break
		}
	}
	return b.String()
}
