package common

import (
	"net/http"

	"github.com/datvtph41107/bescom/modules/httplib"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/datvtph41107/bescom/services/context"
)

/**
 * middleware := common.RequestContextHandler()
 * handler := middleware(http.HandlerFunc(Handler))
 * http.ListenAndServe(":8080", handler)
 */
func RequestContextHandler() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := context.WrapResponseWriter(w)
			// initial context request
			ctx, finished := reqctx.NewRequestContext(r.Context())
			defer finished()

			r = httplib.RequestWithContext(r, reqctx.FromContext(ctx))

			defer func() {
				if err := recover(); err != nil {
					handlePanic(resp, r, err)
				}
			}()

			next.ServeHTTP(resp, r)
		})
	}
}
