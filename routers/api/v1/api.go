package v1

import (
	"net/http"

	"github.com/datvtph41107/bescom/modules/context"
	"github.com/datvtph41107/bescom/routers/api/v1/misc"

	"github.com/go-chi/chi/v5"
)

func Routes(version string) *chi.Mux {
	r := chi.NewRouter()

	r.NotFound(context.APIHandler(notFound))

	showVersion := context.APIHandler(misc.Version(version))

	r.Get("/version", showVersion)
	r.Head("/version", showVersion)

	return r
}

func notFound(ctx *context.APIContext) {
	ctx.Error(http.StatusNotFound, "Not Found")
}
