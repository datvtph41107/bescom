package context

import (
	"net/http"

	"github.com/datvtph41107/bescom/modules/log"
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

// APIError sends one error response. For 4xx, msg must be safe for the
// caller to see. Never pass raw errors or untrusted input as a public message.
func (ctx *APIContext) APIError(status int, msg string) {
	ctx.apiError(1, status, msg)
}

func (ctx *APIContext) apiError(skip, status int, msg string) {
	if status < 400 || status > 599 {
		status = http.StatusInternalServerError
	}
	if status >= 500 {
		log.ErrorWithSkip(skip+1, "APIError status=%d committed=%t", status, ctx.Written())
		msg = http.StatusText(status)
		if msg == "" {
			msg = http.StatusText(http.StatusInternalServerError)
		}
	}
	ctx.JSON(status, APIError{Message: msg})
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
