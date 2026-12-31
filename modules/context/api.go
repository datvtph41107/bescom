package context

import (
	"context"
	"errors"
	"net/http"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
)

type APIContext struct {
	*Base
}

func APIHandler(handler func(*APIContext)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handler(&APIContext{Base: NewBaseContext(w, r)})
	}
}

type APIError struct {
	Message string `json:"message"`
}

func (ctx *APIContext) APIErrorNotFound(msg ...string) {
	ctx.APIError(
		http.StatusNotFound,
		util.OptionalArg(msg, "Not Found"),
	)
}

func (ctx *APIContext) APIError(status int, msg string) {
	// each wrapper add its own stack frame to the skip count
	// new wrapper, increase skip stack
	ctx.apiError(1, status, msg)
}

// APIErrorAuto publishes errors marked safe in modules/util. Any other error is
// an internal failure: it is logged and the client only learns the status.
func (ctx *APIContext) APIErrorAuto(err error) {
	if msg, code := util.ErrorUnwrapForUser(err); code != 0 {
		ctx.apiError(1, code, msg)
		return
	}
	// The client left, so the server did not fail. An expired deadline is
	// different: the server was too slow and that stays an error.
	if errors.Is(ctx.Req.Context().Err(), context.Canceled) {
		log.Log(1, log.DEBUG, "APIError: client left: %v", err)
		ctx.JSON(http.StatusInternalServerError, APIError{Message: http.StatusText(http.StatusInternalServerError)})
		return
	}
	ctx.apiError(1, http.StatusInternalServerError, err.Error())
}

func (ctx *APIContext) apiError(skip, status int, msg string) {
	// Server failures can carry internal details: log them, publish only the status.
	if status >= http.StatusInternalServerError {
		log.ErrorWithSkip(skip+1, "APIError: %s", msg)

		msg = http.StatusText(status)
	}

	ctx.JSON(status, APIError{
		Message: msg,
	})
}
