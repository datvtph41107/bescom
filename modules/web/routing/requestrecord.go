package routing

import (
	"net/http"
	"time"
)

type requestRecord struct {
	startTime  time.Time
	request    *http.Request
	respWriter http.ResponseWriter
	panicked   bool
}
