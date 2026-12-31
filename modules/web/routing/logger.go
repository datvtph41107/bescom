package routing

import (
	"net/http"
	"time"

	"github.com/datvtph41107/bescom/modules/log"

	"github.com/go-chi/chi/v5"
)

type statusProvider interface {
	WrittenStatus() int
}

func logPrinter(logger *log.LoggerImpl) logPrinterFunc {
	logRequest := func(level log.Level, format string, args ...any) {
		logger.Log(0, log.Event{Level: level, Caller: "HTTPRequest"}, format, args...)
	}
	return func(trigger Event, record *requestRecord) {
		req := record.request
		switch trigger {
		case StartEvent:
			if logger.GetLevel() <= log.TRACE {
				logRequest(log.TRACE, "router: started %s %s for %s",
					req.Method, req.URL.EscapedPath(), req.RemoteAddr)
			}
		case EndEvent:
			if record.panicked {
				logRequest(log.WARN, "router: failed %s %s for %s, panic in %s @ %s",
					req.Method, req.URL.EscapedPath(), req.RemoteAddr, log.Milliseconds(time.Since(record.startTime)), routePattern(req))
				return
			}
			if logger.GetLevel() > log.INFO {
				return
			}
			w, ok := record.respWriter.(statusProvider)
			if !ok {
				logRequest(log.INFO, "router: completed %s %s for %s, status unknown in %s @ %s",
					req.Method, req.URL.EscapedPath(), req.RemoteAddr, log.Milliseconds(time.Since(record.startTime)), routePattern(req))
				return
			}
			status := w.WrittenStatus()
			// net/http commits 200 for a normal return with no writes.
			if status == 0 {
				status = http.StatusOK
			}
			logRequest(log.INFO, "router: completed %s %s for %s, %d %s in %s @ %s",
				req.Method, req.URL.EscapedPath(), req.RemoteAddr,
				status, http.StatusText(status), log.Milliseconds(time.Since(record.startTime)), routePattern(req))
		}
	}
}

// routePattern tells a missing record (/profiles/{username}) from a wrong path
// (/api/v1/*). A match does not prove that the handler ran: a middleware can
// answer first.
func routePattern(req *http.Request) string {
	if pattern := chi.RouteContext(req.Context()).RoutePattern(); pattern != "" {
		return pattern
	}
	return "unknown-route"
}
