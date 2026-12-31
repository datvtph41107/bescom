package common

import (
	"net/http"
	"runtime/debug"

	"github.com/datvtph41107/bescom/modules/context"
	"github.com/datvtph41107/bescom/modules/log"
)

// RequestContextHandler shares response state across middleware and API handlers.
// It must stay outermost: it answers for panics that inner middleware passes on.
func RequestContextHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := context.WrapResponseWriter(w)
		defer func() {
			p := recover()
			if p == nil {
				return
			}
			if p == http.ErrAbortHandler {
				panic(p)
			}
			log.Error("PANIC: %s %s: %v\n%s", r.Method, r.URL.EscapedPath(), p, debug.Stack())
			if resp.WrittenStatus() != 0 {
				panic(http.ErrAbortHandler)
			}
			context.NewBaseContext(resp, r).JSON(http.StatusInternalServerError, context.APIError{
				Message: http.StatusText(http.StatusInternalServerError),
			})
		}()
		next.ServeHTTP(resp, r)
	})
}
