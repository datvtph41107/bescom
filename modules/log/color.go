package log

import (
	"fmt"
	"strconv"
)

type ColorAttribute int

const (
	Reset      ColorAttribute = 0
	Bold       ColorAttribute = 1
	Faint      ColorAttribute = 2
	FgRed      ColorAttribute = 31
	FgGreen    ColorAttribute = 32
	FgYellow   ColorAttribute = 33
	FgBlue     ColorAttribute = 34
	FgMagenta  ColorAttribute = 35
	FgCyan     ColorAttribute = 36
	BgRed      ColorAttribute = 41
	BgMagenta  ColorAttribute = 45
	FgHiYellow ColorAttribute = 93
)

type ColoredValue struct {
	v      any
	colors []ColorAttribute
}

func NewColoredValue(v any, color ...ColorAttribute) *ColoredValue {
	return &ColoredValue{v: v, colors: color}
}

func (c *ColoredValue) Value() any { return c.v }

func ColorBytes(attrs ...ColorAttribute) []byte {
	b := []byte("\x1b[")
	if len(attrs) == 0 {
		attrs = []ColorAttribute{Bold}
	}
	for i, a := range attrs {
		if i > 0 {
			b = append(b, ';')
		}
		b = strconv.AppendInt(b, int64(a), 10)
	}
	return append(b, 'm')
}

var (
	resetBytes   = ColorBytes(Reset)
	fgCyanBytes  = ColorBytes(FgCyan)
	fgGreenBytes = ColorBytes(FgGreen)
	levelColors  = make(map[Level][]byte)
)

// Share the label palette with the router without rebuilding level escapes per event.
func init() {
	for level := TRACE; level <= FATAL; level++ {
		levelColors[level] = ColorBytes(level.ColorAttributes()...)
	}
}

func (c *ColoredValue) Format(state fmt.State, verb rune) {
	_, _ = state.Write(ColorBytes(c.colors...))
	_, _ = fmt.Fprintf(state, fmt.FormatString(state, verb), c.v)
	_, _ = state.Write(resetBytes)
}
