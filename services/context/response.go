package context

import "net/http"

type ResponseWriter interface {
	http.ResponseWriter
	http.Flusher

	WrittenStatus() int
	WrittenSize() int

	Before(fn func(ResponseWriter))
}

var _ ResponseWriter = (*Response)(nil)

type Response struct {
	http.ResponseWriter

	written int
	status  int

	beforeFuncs    []func(ResponseWriter)
	beforeExecuted bool
}

// Flush commits an implicit 200 when the underlying writer supports flushing.
func (r *Response) Flush() {
	f, ok := r.ResponseWriter.(http.Flusher)
	if !ok {
		return
	}

	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}

	f.Flush()
}

func WrapResponseWriter(w http.ResponseWriter) *Response {
	if r, ok := w.(*Response); ok {
		return r
	}

	return &Response{
		ResponseWriter: w,
	}
}

func (r *Response) Write(bs []byte) (int, error) {
	r.runBefore()

	n, err := r.ResponseWriter.Write(bs)
	r.written += n

	// net/http selects 200 before checking Content-Length. Even a failed
	// first Write can leave the final status committed and zero bytes written.
	if r.status == 0 {
		r.status = http.StatusOK
	}

	return n, err
}

func (r *Response) WriteHeader(statusCode int) {
	r.runBefore()

	if r.status != 0 {
		return
	}

	r.ResponseWriter.WriteHeader(statusCode)
	// Informational responses can precede a final response. As in ingress,
	// switching protocols ends the normal HTTP response.
	if statusCode >= 100 && statusCode < 200 && statusCode != http.StatusSwitchingProtocols {
		return
	}
	r.status = statusCode
}

func (r *Response) WrittenStatus() int {
	return r.status
}

func (r *Response) WrittenSize() int {
	return r.written
}

func (r *Response) Before(fn func(ResponseWriter)) {
	r.beforeFuncs = append(r.beforeFuncs, fn)
}

func (r *Response) runBefore() {
	if r.beforeExecuted {
		return
	}

	// Claim the hooks first. A hook may itself write or panic, and recovery
	// may write an error response through this same wrapper.
	r.beforeExecuted = true
	for _, before := range r.beforeFuncs {
		before(r)
	}
}
