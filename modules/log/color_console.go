package log

import "os"

var (
	CanColorStdout = canColor(os.Stdout)
	CanColorStderr = canColor(os.Stderr)
)

func canColor(stream *os.File) bool {
	if os.Getenv("NO_COLOR") != "" ||
		os.Getenv("CI") != "" ||
		os.Getenv("TERM") == "dumb" {
		return false
	}

	return terminalColor(stream.Fd())
}
