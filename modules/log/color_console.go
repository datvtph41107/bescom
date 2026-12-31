package log

import (
	"os"
	"runtime"
)

// CanColorStderr is false for pipes, files and systemd, where escape codes would
// only make the log harder to read. It is also false on Windows, whose older
// consoles print the codes as text. COLORIZE overrides it.
var CanColorStderr = func() bool {
	info, err := os.Stderr.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && runtime.GOOS != "windows"
}()
