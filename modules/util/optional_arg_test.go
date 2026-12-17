package util

import "testing"

func TestOptionalArg(t *testing.T) {
	for _, tc := range []struct {
		name             string
		values, fallback []string
		want             string
	}{
		{"omitted event", nil, nil, ""},
		{"login event", []string{"welcome"}, nil, "welcome"},
		{"default message", nil, []string{"not found"}, "not found"},
		{"empty slice", []string{}, []string{"fallback"}, "fallback"},
		{"explicit empty", []string{""}, []string{"not found"}, ""},
		{"first message", []string{"first", "second"}, []string{"fallback"}, "first"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := OptionalArg(tc.values, tc.fallback...); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOptionalArgZeroValues(t *testing.T) {
	if OptionalArg([]bool{false}, true) || OptionalArg([]int{0}, 42) != 0 {
		t.Fatal("explicit zero value replaced by fallback")
	}
	if OptionalArg[[]byte](nil) != nil || OptionalArg([][]byte{nil}, []byte{1}) != nil {
		t.Fatal("expected nil slice")
	}
}
