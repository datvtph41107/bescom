package log

import "io"

type WriterMode struct {
	Level Level
}

type EventWriter struct {
	Name   string
	Mode   WriterMode
	Output io.Writer
}
