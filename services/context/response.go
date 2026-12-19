package context

import "net/http"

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

func (r *Response) Write(bs []byte) (int, error) {
	size, err := r.ResponseWriter.Write(bs)
	r.written += size

	if err != nil {
		return size, err
	}

	if r.status == 0 {
		r.status = http.StatusOK
	}

	return size, err
}

func (r *Response) WriteHeader(statusCode int) {
	if r.status != 0 {
		return
	}

	r.ResponseWriter.WriteHeader(statusCode)
	r.status = statusCode
}

func (r *Response) WrittenStatus() int {
	return r.status
}

func (r *Response) WrittenSize() int {
	return r.written
}
