package log

import (
	"github.com/mattn/go-isatty"
	"golang.org/x/sys/windows"
)

func terminalColor(fd uintptr) bool {
	handle := windows.Handle(fd)

	var mode uint32

	if err := windows.GetConsoleMode(
		handle,
		&mode,
	); err != nil {
		return isatty.IsCygwinTerminal(fd)
	}

	const vt = windows.ENABLE_PROCESSED_OUTPUT |
		windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING

	return mode&vt == vt ||
		windows.SetConsoleMode(handle, mode|vt) == nil
}
