// Package httplib connects HTTP requests to the per-request data store.
package httplib

import (
	"context"
	"net/http"

	"github.com/datvtph41107/bescom/modules/reqctx"
)

type contextKeyType string

const contextKeyRequest contextKeyType = "request"

// RequestWithContext binds the request copy passed to the next handler.
// MultipartForm may be populated long after this function returns.
func RequestWithContext(
	req *http.Request,
	ctx reqctx.RequestContext,
) *http.Request {
	bound := req.WithContext(ctx)

	ctx.AddCleanUp(func() { // chưa gọi -> lưu vào slice
		if form := bound.MultipartForm; form != nil {
			_ = form.RemoveAll()
		}
	})

	ctx.SetContextValue(contextKeyRequest, bound)

	return bound
}

// RequestFromContext returns the most recently bound request or nil.
func RequestFromContext(ctx context.Context) *http.Request {
	req, _ := ctx.Value(contextKeyRequest).(*http.Request)
	return req
}
