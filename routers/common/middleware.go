package common

import (
	"net/http"

	"github.com/datvtph41107/bescom/modules/context"
)

// RequestContextHandler shares response state across middleware and API handlers.
func RequestContextHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(context.WrapResponseWriter(w), r)
	})
}
