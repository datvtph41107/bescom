package context

import (
	"context"
	"errors"
	"net/http"
	"syscall"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/util"
)

// APIContext is the request-scoped API entry point. User and permissions
// belong to authentication and authorization middleware when wired.
type APIContext struct {
	*Base
}

// APIError is the parallel router's error body. Message is for display,
// not for programmatic decisions. URL stays empty until API docs exist.
type APIError struct {
	Message string `json:"message"`
	URL     string `json:"url"`
}

// APIErrorNotFound sends a 404. Omit msg when absence and lack of access
// must look alike. An explicit message must be safe for public display.
func (ctx *APIContext) APIErrorNotFound(msg ...string) {
	message := "not found"
	if len(msg) > 0 {
		message = msg[0]
	}
	ctx.JSON(http.StatusNotFound, APIError{Message: message})
}

// APIError sends one error response. For 4xx, msg must be safe for the
// caller to see. Never pass raw errors or untrusted input as a public message.
func (ctx *APIContext) APIError(status int, msg string) {
	ctx.apiError(1, status, msg, "")
}

func (ctx *APIContext) apiError(skip, status int, msg, cause string) {
	if status < 400 || status > 599 {
		status = http.StatusInternalServerError
	}
	if status >= 500 {
		if cause != "" {
			cause = " cause=" + cause
		}
		log.ErrorWithSkip(skip+1, "APIError status=%d committed=%t%s", status, ctx.Written(), cause)
		msg = http.StatusText(status)
		if msg == "" {
			msg = http.StatusText(http.StatusInternalServerError)
		}
	}
	ctx.JSON(status, APIError{Message: msg})
}

// APIErrorAuto accepts an operation error after domain-specific mapping.
func (ctx *APIContext) APIErrorAuto(err error) {
	ctx.apiErrorAuto(1, err)
}

// APIErrorInternal follows the same public error rules as APIErrorAuto.
func (ctx *APIContext) APIErrorInternal(err error) {
	ctx.apiErrorAuto(1, err)
}

func (ctx *APIContext) apiErrorAuto(skip int, err error) {
	if msg, code := util.ErrorUnwrapForUser(err); msg != "" {
		ctx.apiError(skip+1, code, msg, "")
		return
	}

	// Only fixed diagnostic labels enter the log. Do not format err.
	cause := "unknown"
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		cause = "deadline_exceeded"
	case errors.Is(err, context.Canceled):
		cause = "canceled"
	case errors.Is(err, syscall.ECONNREFUSED):
		cause = "connection_refused"
	}
	ctx.apiError(skip+1, http.StatusInternalServerError, "", cause)
}

type apiContextKeyType struct{}

var apiContextKey apiContextKeyType

// GetAPIContext requires APIContexter on the current handler chain.
func GetAPIContext(req *http.Request) *APIContext {
	ctx, ok := req.Context().Value(apiContextKey).(*APIContext)
	if !ok {
		panic("context: APIContexter must run before GetAPIContext")
	}

	return ctx
}

// APIContexter runs inside common.RequestContextHandler on API routes only.
func APIContexter() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := &APIContext{Base: NewBaseContext(w, r)}
			ctx.SetContextValue(apiContextKey, ctx)
			ctx.RespHeader().Set("Cache-Control", "no-store")

			next.ServeHTTP(ctx.Resp, ctx.Req)
		})
	}
}
