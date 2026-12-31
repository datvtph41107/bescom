package user

import (
	"net/http"

	"github.com/datvtph41107/bescom/models/db"
	"github.com/datvtph41107/bescom/modules/context"
	"github.com/datvtph41107/bescom/modules/structs"
	user_service "github.com/datvtph41107/bescom/services/user"
)

func PublicProfile(e db.Engine) func(*context.APIContext) {
	return func(ctx *context.APIContext) {
		profile, err := user_service.GetPublicProfile(ctx.Req.Context(), e, ctx.Req.PathValue("username"))
		if err != nil {
			ctx.APIErrorAuto(err)
			return
		}
		ctx.JSON(http.StatusOK, structs.PublicProfile(*profile))
	}
}
