package context

import (
	"encoding/json"
	"net/http"

	"github.com/datvtph41107/bescom/modules/log"
)

type Base struct {
	Resp *Response
	Req  *http.Request
}

func NewBaseContext(w http.ResponseWriter, r *http.Request) *Base {
	return &Base{Resp: WrapResponseWriter(w), Req: r}
}

func (b *Base) Written() bool {
	return b.Resp.WrittenStatus() != 0
}

// JSON commits the status before encoding. Handlers must send one JSON response.
func (b *Base) JSON(status int, content any) {
	b.Resp.Header().Set("Content-Type", "application/json")
	b.Resp.WriteHeader(status)
	if err := json.NewEncoder(b.Resp).Encode(content); err != nil {
		log.Error("Render JSON failed: %v", err)
	}
}
