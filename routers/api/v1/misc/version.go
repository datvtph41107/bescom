package misc

import (
	"net/http"

	"github.com/datvtph41107/bescom/modules/context"
)

func Version(version string) func(*context.APIContext) {
	return func(ctx *context.APIContext) {
		ctx.JSON(http.StatusOK, map[string]string{
			"version": version,
		})
	}
}
