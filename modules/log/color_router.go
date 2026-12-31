package log

import (
	"fmt"
	"time"
)

// ColoredStatus shows s in the color of the HTTP status.
func ColoredStatus(status int, s any) *ColoredValue {
	switch {
	case status == 304:
		return NewColoredValue(s, FgCyan)
	case status == 401 || status == 403:
		return NewColoredValue(s, Bold, FgMagenta)
	case status >= 500:
		return NewColoredValue(s, Bold, BgRed)
	case status >= 400:
		return NewColoredValue(s, Bold, FgRed)
	case status >= 300:
		return NewColoredValue(s, FgYellow)
	case status >= 200:
		return NewColoredValue(s, FgGreen)
	}
	return NewColoredValue(s, Bold)
}

func ColoredMethod(method string) *ColoredValue {
	switch method {
	case "GET":
		return NewColoredValue(method, FgBlue)
	case "HEAD":
		return NewColoredValue(method, FgBlue, Faint)
	case "POST":
		return NewColoredValue(method, FgGreen)
	case "PUT":
		return NewColoredValue(method, FgYellow, Faint)
	case "PATCH":
		return NewColoredValue(method, FgCyan)
	case "DELETE":
		return NewColoredValue(method, FgRed)
	}
	return NewColoredValue(method, Bold)
}

// ColoredTime always uses milliseconds, so lines compare at a glance.
func ColoredTime(d time.Duration) *ColoredValue {
	s := fmt.Sprintf("%.1fms", float64(d.Microseconds())/1000)
	switch {
	case d < 10*time.Millisecond:
		return NewColoredValue(s, FgGreen)
	case d < 100*time.Millisecond:
		return NewColoredValue(s, Bold)
	case d < time.Second:
		return NewColoredValue(s, FgYellow)
	case d < 5*time.Second:
		return NewColoredValue(s, Bold, FgRed)
	case d < 10*time.Second:
		return NewColoredValue(s, BgRed)
	}
	return NewColoredValue(s, BgMagenta)
}
