package context

import "net/http"

// APIContext is the request-scoped API entry point. User and permissions
// belong to authentication and authorization middleware when wired.
type APIContext struct {
	*Base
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
