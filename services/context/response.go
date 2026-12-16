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

// flush -> chưa có requirement used
// bổ sung để toàn diện về http - ResponseWriter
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

	if err == nil && r.status == 0 {
		r.status = http.StatusOK
	}

	return n, err
}

func (r *Response) WriteHeader(statusCode int) {
	r.runBefore()

	if r.status == 0 {
		r.ResponseWriter.WriteHeader(statusCode)
		r.status = statusCode
	}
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

	for _, before := range r.beforeFuncs {
		before(r)
	}

	r.beforeExecuted = true
}
