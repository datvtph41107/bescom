package misc

import (
	"net/http"

	"github.com/datvtph41107/bescom/modules/context"
	"github.com/datvtph41107/bescom/modules/structs"
)

func Version(version string) func(*context.APIContext) {
	return func(ctx *context.APIContext) {
		ctx.JSON(http.StatusOK, &structs.ServerVersion{
			Version: version,
		})
	}
}
