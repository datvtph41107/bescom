package context

import (
	"encoding/json"
	"net/http"

	"github.com/datvtph41107/bescom/modules/httplib"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
)

type BaseContextKeyType struct{}

var BaseContextKey BaseContextKeyType

// Base shares request state with middleware. The outer middleware owns cleanup.
type Base struct {
	reqctx.RequestContext

	Resp ResponseWriter
	Req  *http.Request

	Data reqctx.ContextData
}

func NewBaseContext(resp http.ResponseWriter, req *http.Request) *Base {
	rc := reqctx.FromContext(req.Context())

	if rc == nil {
		panic("context: RequestContextHandler must run before NewBaseContext")
	}
	if rc.GetContextValue(BaseContextKey) != nil {
		panic("context: duplicate Base in one request")
	}
	// A router or middleware may have replaced the request with a child copy.
	// Reuse the existing binding when possible. Never discard child deadlines.
	if httplib.RequestFromContext(rc) != req {
		req = httplib.RequestWithContext(req, rc)
	}

	b := &Base{
		RequestContext: rc,
		Resp:           WrapResponseWriter(resp),
		Req:            req,
		Data:           rc.GetData(),
	}
	rc.SetContextValue(BaseContextKey, b)

	return b
}

func (b *Base) Written() bool {
	return b.WrittenStatus() != 0
}

func (b *Base) WrittenStatus() int {
	return b.Resp.WrittenStatus()
}

func (b *Base) Status(status int) {
	b.Resp.WriteHeader(status)
}

func (b *Base) Write(bs []byte) (int, error) {
	return b.Resp.Write(bs)
}

func (b *Base) RespHeader() http.Header {
	return b.Resp.Header()
}

// JSON is for one complete, non-streaming response. Encode before committing
// the status, so an unsupported value cannot turn into a successful response.
func (b *Base) JSON(status int, content any) {
	if b.Written() {
		return
	}

	data, err := json.Marshal(content)
	if err != nil {
		WriteJSONEncodingError(b.Resp, err)
		return
	}

	b.RespHeader().Set("Content-Type", "application/json;charset=utf-8")
	b.Status(status)

	if _, err = b.Write(data); err != nil {
		LogJSONWriteError(1, b.Resp, err)
	}
}

// WriteJSONEncodingError preserves the browser's body.status contract.
// A fixed body avoids invoking a failing marshaler a second time.
func WriteJSONEncodingError(w http.ResponseWriter, err error) {
	id := w.Header().Get("X-Request-ID")
	log.ErrorWithSkip(2, "JSON encoding failed type=%T request_id=%s", err, id)
	if resp, ok := w.(ResponseWriter); ok && resp.WrittenStatus() != 0 {
		return
	}
	w.Header().Del("Content-Length")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusInternalServerError)
	if _, err := w.Write([]byte("{\"status\":\"internal_error\"}\n")); err != nil {
		LogJSONWriteError(2, w, err)
	}
}

// LogJSONWriteError keeps the diagnostic independent of optional router logs.
// Skip the JSON helpers to identify the caller that selected the response.
func LogJSONWriteError(skip int, w http.ResponseWriter, err error) {
	log.ErrorWithSkip(skip+1, "JSON response write failed type=%T request_id=%s", err, w.Header().Get("X-Request-ID"))
}
