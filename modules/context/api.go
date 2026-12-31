package context

import (
	"encoding/json"
	"net/http"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
)

type APIContext struct {
	Resp http.ResponseWriter
	Req  *http.Request
}

func APIHandler(handler func(*APIContext)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handler(&APIContext{
			Resp: w,
			Req:  r,
		})
	}
}

func (ctx *APIContext) JSON(status int, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		status = http.StatusInternalServerError
		body = []byte(`{"message":"Internal Server Error"}`)
	}

	ctx.Resp.Header().Set("Content-Type", "application/json")
	ctx.Resp.WriteHeader(status)

	_, _ = ctx.Resp.Write(append(body, '\n'))
}

/**
 * Description: Error Context
 */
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

func (ctx *APIContext) apiError(skip, status int, msg string) {
	if status == http.StatusInternalServerError {
		log.ErrorWithSkip(skip+1, "APIError: %s", msg)

		msg = http.StatusText(status)
	}

	ctx.JSON(status, APIError{
		Message: msg,
	})
}
