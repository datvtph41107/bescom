package util

/*
*
  - Returns argument, default value, or zero value.
  - Usage:
  - OptionalArg([]string{"hello"}, "default") // "hello"
  - OptionalArg([]bool{true}, false)           // true
  - OptionalArg([]int{10}, 0)                  // 10
  - OptionalArg([]string{}, "default")         // "default"
  - OptionalArg([]bool{})                      // false
  - OptionalArg([]int{})                       // 0
*/
func OptionalArg[T any](optArg []T, defaultValue ...T) (result T) {
	if len(optArg) > 0 {
		return optArg[0]
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}

	return result
}
