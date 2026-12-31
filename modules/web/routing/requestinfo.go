package routing

import (
	"net/http"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
)

// NewRequestInfoHandler runs after common.RequestContextHandler.
// Logger routes are fixed before the HTTP server starts.
func NewRequestInfoHandler() func(http.Handler) http.Handler {
	logger := log.GetLogger("router")
	manager := loggerRequestManager{logPrint: logPrinter(logger)}
	return func(next http.Handler) http.Handler {
		if logger.GetLevel() == log.NONE {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			record := &requestRecord{
				startTime:  time.Now(),
				request:    r,
				respWriter: w,
			}
			end := manager.handleRequestRecord(record)
			defer end()
			next.ServeHTTP(w, r)
		})
	}
}
