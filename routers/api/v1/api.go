package v1

import (
	"github.com/datvtph41107/bescom/routers/api/v1/misc"

	"github.com/go-chi/chi/v5"
)

func Routes(version string) *chi.Mux {
	r := chi.NewRouter()
	showVersion := misc.Version(version)
	r.Get("/version", showVersion)
	r.Head("/version", showVersion)
	return r
}
