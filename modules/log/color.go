package log

import (
	"fmt"
	"slices"
	"strconv"
)

// ColorAttribute is one ANSI SGR code. The palette follows Gitea.
type ColorAttribute int

const (
	Reset ColorAttribute = 0
	Bold  ColorAttribute = 1
	Faint ColorAttribute = 2

	FgRed     ColorAttribute = 31
	FgGreen   ColorAttribute = 32
	FgYellow  ColorAttribute = 33
	FgBlue    ColorAttribute = 34
	FgMagenta ColorAttribute = 35
	FgCyan    ColorAttribute = 36

	BgRed     ColorAttribute = 41
	BgMagenta ColorAttribute = 45
)

// ColoredValue is a log argument that has a color only in a writer with Colorize.
type ColoredValue struct {
	v      any
	colors []ColorAttribute
}

func NewColoredValue(v any, colors ...ColorAttribute) *ColoredValue {
	return &ColoredValue{v: v, colors: colors}
}

func (c *ColoredValue) Format(f fmt.State, verb rune) {
	_, _ = f.Write(appendColor(nil, c.colors...))
	_, _ = fmt.Fprintf(f, fmt.FormatString(f, verb), c.v)
	_, _ = f.Write(appendColor(nil, Reset))
}

func appendColor(buf []byte, colors ...ColorAttribute) []byte {
	buf = append(buf, "\033["...)
	for i, color := range colors {
		if i > 0 {
			buf = append(buf, ';')
		}
		buf = strconv.AppendInt(buf, int64(color), 10)
	}
	return append(buf, 'm')
}

func hasColor(args []any) bool {
	return slices.ContainsFunc(args, func(arg any) bool {
		_, ok := arg.(*ColoredValue)
		return ok
	})
}

func withoutColors(args []any) []any {
	if !hasColor(args) {
		return args
	}
	plain := slices.Clone(args)
	for i, arg := range plain {
		if c, ok := arg.(*ColoredValue); ok {
			plain[i] = c.v
		}
	}
	return plain
}
