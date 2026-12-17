package log

import (
	"net/url"
	"reflect"
	"strings"
)

// LogStringer is an explicit representation for direct arguments to the logger.
// It does not sanitize nested data. Callers must not log whole request objects.
type LogStringer interface{ LogString() string }

func asLogStringer(v any) (LogStringer, bool) {
	if s, ok := v.(LogStringer); ok {
		return s, true
	}
	t := reflect.TypeOf(v)
	if t == nil || t.Kind() != reflect.Struct ||
		!reflect.PointerTo(t).Implements(reflect.TypeFor[LogStringer]()) {
		return nil, false
	}
	ptr := reflect.New(t)
	ptr.Elem().Set(reflect.ValueOf(v))
	return ptr.Interface().(LogStringer), true
}

func messageArg(v any) (any, bool) {
	if s, ok := asLogStringer(v); ok {
		rv := reflect.ValueOf(s)
		if rv.Kind() == reflect.Pointer && rv.IsNil() {
			return "<nil>", true
		}
		// Resolve before fmt, including %#v, so the original struct is not dumped.
		return s.LogString(), true
	}
	if str, ok := v.(string); ok {
		safe := protectSensitiveInfo(str)
		return safe, safe != str
	}
	return v, false
}

// Only covers standalone HTTP(S) URL strings. Paths and free text may still be sensitive.
func protectSensitiveInfo(s string) string {
	scheme, _, found := strings.Cut(s, "://")
	if !found || !(strings.EqualFold(scheme, "http") || strings.EqualFold(scheme, "https")) {
		return s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "<invalid URL>"
	}
	u.User = nil
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	u.RawFragment = ""
	return u.String()
}

// A colored rendering is only needed for explicitly highlighted values.
// Resolve LogString once, without mutating the caller's variadic slice.
func prepareArgs(args []any, colorize bool) (plain, colored []any) {
	plain = args
	copied := false
	for i, arg := range args {
		cv, isColor := arg.(*ColoredValue)
		if isColor {
			arg = nil
			if cv != nil {
				arg = cv.v
			}
		}
		value, changed := messageArg(arg)
		if !changed && !isColor {
			continue
		}
		if !copied {
			plain = append([]any(nil), args...)
			copied = true
		}
		plain[i] = value
		if cv != nil && colorize {
			if colored == nil {
				colored = append([]any(nil), plain...)
			}
			colored[i] = NewColoredValue(value, cv.colors...)
		} else if colored != nil {
			colored[i] = value
		}
	}
	return plain, colored
}
