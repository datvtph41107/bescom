package util

import (
	"errors"
	"net/http"
)

// Only these fixed messages may cross the API boundary.
var (
	ErrInvalidArgument = errorForUser{http.StatusBadRequest, "invalid argument"}
	ErrNotExist        = errorForUser{http.StatusNotFound, "resource does not exist"}
)

type errorForUser struct {
	code int
	msg  string
}

func (e errorForUser) Error() string { return e.msg }

// ErrorUnwrapForUser accepts a single chain. A joined error may also
// contain an internal failure, so it cannot authorize a client response.
func ErrorUnwrapForUser(err error) (msg string, code int) {
	for ; err != nil; err = errors.Unwrap(err) {
		if e, ok := err.(errorForUser); ok {
			return e.msg, e.code
		}
	}
	return "", 0
}
