package main

import (
	"context"
	"net/http"
	"time"

	"github.com/datvtph41107/bescom/modules/web/routing"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Resolve the declaration at registration, but only publish it when ServeMux
// dispatches the handler. A session rejection must not name the endpoint.
func withHandlerInfo(info *routing.FuncInfo, handler http.HandlerFunc) http.HandlerFunc {
	if handler == nil {
		return nil // keep ServeMux's registration-time nil handler check
	}
	return func(w http.ResponseWriter, r *http.Request) {
		routing.RecordRoutePattern(r.Context(), r.Pattern)
		defer routing.RecordFuncInfo(r.Context(), info)()
		handler(w, r)
	}
}

// Bind the receiver only after resolving the declaration. The same method
// supplies the log label and handles the request, with no reflective calls.
func bindAuthHandler(auth *authService, method func(*authService, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return withHandlerInfo(routing.GetFuncInfo(method), func(w http.ResponseWriter, r *http.Request) {
		method(auth, w, r)
	})
}

func newRouter(auth *authService, ready http.HandlerFunc) http.Handler {
	mux := http.NewServeMux()

	handle := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, withHandlerInfo(routing.GetFuncInfo(handler), handler))
	}
	handleAuth := func(pattern string, method func(*authService, http.ResponseWriter, *http.Request)) {
		mux.HandleFunc(pattern, bindAuthHandler(auth, method))
	}

	handle("GET /health", healthHandler)
	handle("GET /ready", ready)

	handleAuth("POST /api/v1/auth/register", (*authService).register)
	handleAuth("POST /api/v1/auth/login", (*authService).login)

	handleAuth("POST /api/v1/auth/register/verify", (*authService).verifyRegistration)
	handleAuth("POST /api/v1/auth/register/verify/link", (*authService).verifyRegistrationLink)
	handleAuth("POST /api/v1/auth/register/status", (*authService).registrationStatus)
	handleAuth("POST /api/v1/auth/register/resend", (*authService).resendRegistration)
	handleAuth("POST /api/v1/auth/password/forgot", (*authService).forgotPasswordLink)
	handleAuth("POST /api/v1/auth/password/reset", (*authService).resetPassword)
	handleAuth("POST /api/v1/auth/logout", (*authService).logout)
	handleAuth("GET /api/v1/me", (*authService).me)
	handleAuth("POST /api/v1/auth/reauth", (*authService).reauthenticate)
	handleAuth("POST /api/v1/me/email/change/reauth", (*authService).requestEmailChangeReauth)
	handleAuth("POST /api/v1/me/password/change", (*authService).changePassword)
	handleAuth("POST /api/v1/me/email/change/request", (*authService).requestEmailChange)
	handleAuth("POST /api/v1/me/email/change/verify", (*authService).verifyEmailChange)
	handleAuth("GET /api/v1/me/sign-in-methods", (*authService).signInMethods)
	handleAuth("POST /api/v1/me/sign-in-methods/google/unlink", (*authService).unlinkGoogle)
	handleAuth("GET /api/v1/auth/session", (*authService).sessionStatus)
	handleAuth("GET /api/v1/auth/browser-sessions", (*authService).browserSessions)
	handleAuth("POST /api/v1/auth/session/activity", (*authService).sessionActivity)
	handleAuth("GET /api/v1/me/sessions", (*authService).listSessions)
	handleAuth("DELETE /api/v1/me/sessions/{id}", (*authService).revokeSession)
	handleAuth("POST /api/v1/me/sessions/revoke-others", (*authService).revokeOthers)
	handleAuth("POST /api/v1/me/sessions/revoke-all", (*authService).revokeAll)
	handleAuth("GET /api/v1/me/profile", (*authService).getProfile)
	handleAuth("GET /api/v1/profiles/{username}", (*authService).publicProfile)
	handleAuth("GET /api/v1/me/notification-preferences", (*authService).notificationPreferences)
	handleAuth("PUT /api/v1/me/notification-preferences", (*authService).updateNotificationPreference)
	handleAuth("PUT /api/v1/me/profile", (*authService).saveProfile)
	handleAuth("POST /api/v1/auth/password/forgot/link", (*authService).forgotPasswordLink)
	handleAuth("POST /api/v1/auth/password/reset/link/validate", (*authService).validatePasswordResetLink)
	handleAuth("POST /api/v1/auth/google/start", (*authService).googleStart)
	handleAuth("POST /api/v1/auth/google/complete", (*authService).googleComplete)

	handleAuth("GET /api/v1/me/teams", (*authService).listTeams)
	handleAuth("POST /api/v1/me/teams", (*authService).createTeam)
	handleAuth("GET /api/v1/me/teams/{id}", (*authService).getTeam)
	handleAuth("PUT /api/v1/me/teams/{id}", (*authService).updateTeamProfile)
	handleAuth("POST /api/v1/me/teams/{id}/transfer", (*authService).transferTeamOwnership)
	handleAuth("GET /api/v1/me/teams/{id}/members", (*authService).listTeamMembers)
	handleAuth("POST /api/v1/me/teams/{id}/invitations", (*authService).inviteTeamMember)
	handleAuth("GET /api/v1/me/team-invitations", (*authService).listOwnTeamInvitations)
	handleAuth("POST /api/v1/me/team-invitations/{id}/{action}", (*authService).respondTeamInvitation)
	handleAuth("DELETE /api/v1/me/teams/{id}/invitations/{invitationId}", (*authService).revokeTeamInvitation)
	handleAuth("PUT /api/v1/me/teams/{id}/members/{userId}", (*authService).changeTeamMemberRole)
	handleAuth("DELETE /api/v1/me/teams/{id}/members/{userId}", (*authService).removeTeamMember)
	handleAuth("POST /api/v1/me/teams/{id}/leave", (*authService).leaveTeam)
	handleAuth("POST /api/v1/me/teams/{id}/sessions/revoke", (*authService).revokeTeamSessions)
	handleAuth("POST /api/v1/me/teams/{id}/workspaces", (*authService).createTeamWorkspace)
	handleAuth("POST /api/v1/me/teams/{id}/delete", (*authService).deleteTeam)
	handleAuth("GET /api/v1/me/resources", (*authService).listOwnMaterials)
	handleAuth("GET /api/v1/me/resources/{resourceId}", (*authService).getOwnMaterial)
	handleAuth("DELETE /api/v1/me/resources/{resourceId}", (*authService).deleteOwnMaterial)
	handleAuth("GET /api/v1/me/workspaces/{id}/resources", (*authService).listWorkspaceMaterials)
	handleAuth("POST /api/v1/me/workspaces/{id}/resources", (*authService).createWorkspaceMaterial)
	handleAuth("GET /api/v1/me/workspaces/{id}/resources/{resourceId}", (*authService).getWorkspaceMaterial)
	handleAuth("PUT /api/v1/me/workspaces/{id}/resources/{resourceId}", (*authService).attachWorkspaceMaterial)
	handleAuth("DELETE /api/v1/me/workspaces/{id}/resources/{resourceId}", (*authService).detachWorkspaceMaterial)
	handleAuth("POST /api/v1/me/workspaces/{id}/resources/{resourceId}/notes", (*authService).addWorkspaceNote)
	handleAuth("DELETE /api/v1/me/workspaces/{id}/resources/{resourceId}/notes/{noteId}", (*authService).deleteWorkspaceNote)
	handleAuth("GET /api/v1/me/workspaces", (*authService).listWorkspaces)
	handleAuth("POST /api/v1/me/workspaces", (*authService).createWorkspace)
	handleAuth("GET /api/v1/me/workspaces/{id}", (*authService).getWorkspace)
	handleAuth("GET /api/v1/me/workspaces/{id}/settings", (*authService).getWorkspaceSettings)
	handleAuth("POST /api/v1/me/workspaces/{id}/access", (*authService).enterWorkspace)
	handleAuth("POST /api/v1/me/workspaces/{id}", (*authService).changeWorkspace)
	handleAuth("POST /api/v1/me/delete", (*authService).handleDeleteUser)
	handleAuth("GET /api/v1/me/security-history", (*authService).securityHistory)
	handleAuth("POST /api/v1/me/data/export", (*authService).exportAccountData)

	return withMailLocale(auth.sessionTransport(captureMatchedRoute(mux)))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeStatus(w, http.StatusOK, "ok")
}

func readyHandler(
	pool *pgxpool.Pool,
	timeout time.Duration,
) http.HandlerFunc {
	expected, schemaErr := expectedSchemaVersion()
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(
			r.Context(),
			timeout,
		)
		defer cancel()

		if schemaErr != nil || verifySchema(ctx, pool, expected) != nil {
			writeStatus(
				w,
				http.StatusServiceUnavailable,
				"not ready",
			)
			return
		}

		writeStatus(w, http.StatusOK, "ready")
	}
}
