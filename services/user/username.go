package user

import "strings"

// normalizeUsername leaves non-ASCII input alone: folding could turn a Unicode
// lookalike into someone else's username.
func normalizeUsername(value string) string {
	value = strings.TrimSpace(value)
	for i := range len(value) {
		if value[i] >= 0x80 {
			return value
		}
	}
	return strings.ToLower(value)
}

// validUsername expects 3 to 32 characters of a-z, 0-9 or a non-leading underscore.
func validUsername(value string) bool {
	if len(value) < 3 || len(value) > 32 {
		return false
	}
	for i := range len(value) {
		c := value[i]
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || i > 0 && c == '_' {
			continue
		}
		return false
	}
	return true
}
