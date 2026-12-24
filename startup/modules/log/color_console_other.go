//go:build !windows

package log

import "github.com/mattn/go-isatty"

func terminalColor(fd uintptr) bool {
	return isatty.IsTerminal(fd)
}
