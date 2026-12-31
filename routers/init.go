package routers

import (
	"fmt"
	"net/http"

	"github.com/datvtph41107/bescom/models/db"
	"github.com/datvtph41107/bescom/modules/web/routing"
	apiv1 "github.com/datvtph41107/bescom/routers/api/v1"
	"github.com/datvtph41107/bescom/routers/common"

	"github.com/go-chi/chi/v5"
)

func NormalRoutes(version string, engine db.Engine) *chi.Mux {
	r := chi.NewRouter()
	r.Use(common.RequestContextHandler)
	r.Use(routing.NewRequestInfoHandler())

	r.Get("/", home)
	r.Head("/", home)
	r.Mount("/api/v1", apiv1.Routes(version, engine))
	return r
}

func home(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(w, "Welcome to BESCOM")
}
