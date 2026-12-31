package common

import (
	"context"
	"net/http"
	"time"
)

// RequestDeadline bounds everything a handler does with the request context.
// For a database route that is both the wait for a pooled connection and the query.
func RequestDeadline(limit time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), limit)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
