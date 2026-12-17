package util

// OptionalArg selects the first supplied argument, even if it is zero.
// When omitted, it returns the first fallback or the zero value of T.
// Callers should supply at most one argument and one fallback.
func OptionalArg[T any](args []T, fallback ...T) T {
	if len(args) == 0 {
		args = fallback
	}
	if len(args) != 0 {
		return args[0]
	}
	var zero T
	return zero
}
