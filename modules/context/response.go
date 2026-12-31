package context

import "net/http"

// Response tracks the final status and bytes accepted by the underlying writer.
type Response struct {
	http.ResponseWriter
	status  int
	written int
}

func WrapResponseWriter(w http.ResponseWriter) *Response {
	if resp, ok := w.(*Response); ok {
		return resp
	}
	return &Response{ResponseWriter: w}
}

func (r *Response) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (r *Response) WriteHeader(code int) {
	if r.status != 0 {
		return
	}
	r.ResponseWriter.WriteHeader(code)
	// Informational responses other than 101 allow a later final status.
	if code >= 200 || code == http.StatusSwitchingProtocols {
		r.status = code
	}
}

func (r *Response) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	n, err := r.ResponseWriter.Write(p)
	r.written += n
	return n, err
}

func (r *Response) WrittenStatus() int { return r.status }
func (r *Response) WrittenSize() int   { return r.written }
