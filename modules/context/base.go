package context

import (
	"encoding/json"
	"log"
	"net/http"
)

type Base struct {
	Resp http.ResponseWriter
	Req  *http.Request
}

func (b *Base) JSON(status int, content any) {
	b.Resp.Header().Set("Content-Type", "application/json")
	b.Resp.WriteHeader(status)

	if err := json.NewEncoder(b.Resp).Encode(content); err != nil {
		log.Printf("Render JSON failed: %v", err)
	}
}
