package v1

import (
	"github.com/datvtph41107/bescom/models/db"
	"github.com/datvtph41107/bescom/modules/context"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/routers/api/v1/misc"
	"github.com/datvtph41107/bescom/routers/api/v1/user"
	"github.com/datvtph41107/bescom/routers/common"

	"github.com/go-chi/chi/v5"
)

// Routes mounts database routes only when an engine is given.
func Routes(version string, engine db.Engine) *chi.Mux {
	r := chi.NewRouter()

	r.NotFound(context.APIHandler(notFound))

	showVersion := context.APIHandler(misc.Version(version))

	r.Get("/version", showVersion)
	r.Head("/version", showVersion)

	if engine != nil {
		r.Group(func(r chi.Router) {
			r.Use(common.RequestDeadline(setting.Database.QueryTimeout))

			showProfile := context.APIHandler(user.PublicProfile(engine))
			r.Get("/profiles/{username}", showProfile)
			r.Head("/profiles/{username}", showProfile)
		})
	}

	return r
}

func notFound(ctx *context.APIContext) {
	ctx.APIErrorNotFound()
}
