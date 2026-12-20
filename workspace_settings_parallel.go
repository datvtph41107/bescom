package main

import (
	"context"
	"errors"
	"net/http"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/web/routing"
	"github.com/datvtph41107/bescom/routers/common"
	web "github.com/datvtph41107/bescom/services/context"
	"github.com/jackc/pgx/v5"
)

// parallelWorkspaceSettings is for an isolated GET route with an {id} path
// value. The live router still uses getWorkspaceSettings.
func (a *authService) parallelWorkspaceSettings() http.Handler {
	// Resolve the declaration once. A session rejection must not name this endpoint.
	method := (*authService).getWorkspaceSettingsAPI
	info := routing.GetFuncInfo(method)
	endpoint := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		ctx := web.GetAPIContext(r)
		routing.RecordRoutePattern(r.Context(), r.Pattern)
		defer routing.RecordFuncInfo(r.Context(), info)()
		method(a, ctx)
	})
	return a.sessionTransport(common.RequestContextHandler()(web.APIContexter()(endpoint)))
}

// The current browser uses body.status for session expiry and translated
// errors. Keep that wire format until the consumer migrates.
func (a *authService) getWorkspaceSettingsAPI(ctx *web.APIContext) {
	id, ok := workspaceID(ctx.Req.PathValue("id"))
	if !ok {
		writeStatus(ctx.Resp, http.StatusBadRequest, "invalid_workspace")
		return
	}
	hash, ok := bearerHash(ctx.Req)
	if !ok {
		writeStatus(ctx.Resp, http.StatusUnauthorized, "invalid_session")
		return
	}

	var result *workspaceSettings
	active, err := a.sessionTx(ctx.Req, hash, func(tx context.Context, q *db.Queries, s db.UserSession) error {
		var readErr error
		result, readErr = readWorkspaceSettings(tx, q, s, id)
		// A missing workspace row is meaningful here. Session and transaction
		// failures outside this operation must not be reported as missing data.
		if errors.Is(readErr, pgx.ErrNoRows) {
			return requestProblem(http.StatusNotFound, "workspace_not_found")
		}
		return readErr
	})
	if err != nil {
		writeRequestError(ctx.Resp, "workspace_settings_read", err)
		return
	}
	if !active {
		writeStatus(ctx.Resp, http.StatusUnauthorized, "invalid_session")
		return
	}
	ctx.JSON(http.StatusOK, result)
}
