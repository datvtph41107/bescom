package context

import (
	"errors"
	"net/http"
)

type ResponseWriter interface {
	http.ResponseWriter

	WrittenStatus() int
	WrittenSize() int
}

type Response struct {
	http.ResponseWriter

	status  int
	written int
}

var _ ResponseWriter = (*Response)(nil)

func WrapResponseWriter(resp http.ResponseWriter) *Response {
	if r, ok := resp.(*Response); ok {
		return r
	}

	return &Response{
		ResponseWriter: resp,
	}
}

func (r *Response) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (r *Response) WriteHeader(code int) {
	if r.status != 0 {
		return
	}
	r.ResponseWriter.WriteHeader(code)
	if code >= 100 && code < 200 && code != http.StatusSwitchingProtocols {
		return
	}
	r.status = code
}

func (r *Response) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	n, err := r.ResponseWriter.Write(p)
	r.written += n
	return n, err
}

// FlushError intercepts ResponseController.Flush, which otherwise unwraps
// past us. A native HTTP flush commits headers before flushing the buffer.
func (r *Response) FlushError() error {
	err := http.NewResponseController(r.ResponseWriter).Flush()
	if r.status == 0 && !errors.Is(err, http.ErrNotSupported) {
		r.status = http.StatusOK
	}
	return err
}

// WrittenStatus is zero until a final status is committed through this wrapper.
func (r *Response) WrittenStatus() int {
	return r.status
}

// WrittenSize counts bytes accepted by Write, including partial writes.
func (r *Response) WrittenSize() int {
	return r.written
}
