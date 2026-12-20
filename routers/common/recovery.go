package common

import (
	"fmt"
	"net/http"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/web/routing"
	"github.com/datvtph41107/bescom/services/context"
)

func handlePanic(
	w context.ResponseWriter,
	r *http.Request,
	err any,
) {
	if err == http.ErrAbortHandler {
		panic(err)
	}

	routing.RecordRecoveredPanic(r.Context())

	// Never format the panic value or raw request path. The source prefix
	// identifies this recovery boundary. The stack identifies the failing call.
	log.Error("request panic method=%q type=%s\n%s", r.Method, fmt.Sprintf("%T", err), log.Stack(0))

	if w.WrittenStatus() != 0 {
		panic(http.ErrAbortHandler)
	}

	http.Error(
		w,
		"Internal Server Error",
		http.StatusInternalServerError,
	)
}
