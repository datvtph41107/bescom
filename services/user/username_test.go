package user

import "testing"

func TestUsername(t *testing.T) {
	for input, want := range map[string]string{
		" Lan_01 ": "lan_01", "abc": "abc",
		"ab": "", "_lan": "", "lan@x": "", "lan dat": "", "": "",
		"\u212Aim":                          "", // KELVIN SIGN lowercases to k
		"a23456789012345678901234567890123": "",
	} {
		got := normalizeUsername(input)
		if !validUsername(got) {
			got = ""
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}
