package common

import (
	"log"
	"net/http"
	"runtime/debug"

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

	log.Printf(
		"PANIC: %s %s: %v\n%s",
		r.Method,
		r.URL.Path,
		err,
		debug.Stack(),
	)

	if w.WrittenStatus() != 0 {
		panic(http.ErrAbortHandler)
	}

	http.Error(
		w,
		"Internal Server Error",
		http.StatusInternalServerError,
	)
}
