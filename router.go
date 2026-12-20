package main

import (
	"context"
	"net/http"
	"time"

	"github.com/datvtph41107/bescom/modules/web/routing"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Bind the receiver only after resolving the declaration. The same method
// supplies the log label and handles the request, with no reflective calls.
func bindAuthHandler(auth *authService, method func(*authService, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	suffix := " @ " + routing.GetFuncInfo(method).String()
	return func(w http.ResponseWriter, r *http.Request) {
		if match, ok := r.Context().Value(matchedRouteKey{}).(*matchedRoute); ok {
			match.handlerSuffix = suffix
		}
		method(auth, w, r)
	}
}

func newRouter(auth *authService, ready http.HandlerFunc) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /ready", ready)

	mux.HandleFunc("POST /api/v1/auth/register", auth.register)
	mux.HandleFunc("POST /api/v1/auth/login", auth.login)

	mux.HandleFunc("POST /api/v1/auth/register/verify", auth.verifyRegistration)
	mux.HandleFunc("POST /api/v1/auth/register/verify/link", auth.verifyRegistrationLink)
	mux.HandleFunc("POST /api/v1/auth/register/status", auth.registrationStatus)
	mux.HandleFunc("POST /api/v1/auth/register/resend", auth.resendRegistration)
	mux.HandleFunc("POST /api/v1/auth/password/forgot", auth.forgotPasswordLink)
	mux.HandleFunc("POST /api/v1/auth/password/reset", auth.resetPassword)
	mux.HandleFunc("POST /api/v1/auth/logout", auth.logout)
	mux.HandleFunc("GET /api/v1/me", auth.me)
	mux.HandleFunc("POST /api/v1/auth/reauth", auth.reauthenticate)
	mux.HandleFunc("POST /api/v1/me/email/change/reauth", auth.requestEmailChangeReauth)
	mux.HandleFunc("POST /api/v1/me/password/change", auth.changePassword)
	mux.HandleFunc("POST /api/v1/me/email/change/request", auth.requestEmailChange)
	mux.HandleFunc("POST /api/v1/me/email/change/verify", auth.verifyEmailChange)
	mux.HandleFunc("GET /api/v1/me/sign-in-methods", auth.signInMethods)
	mux.HandleFunc("POST /api/v1/me/sign-in-methods/google/unlink", auth.unlinkGoogle)
	mux.HandleFunc("GET /api/v1/auth/session", auth.sessionStatus)
	mux.HandleFunc("GET /api/v1/auth/browser-sessions", auth.browserSessions)
	mux.HandleFunc("POST /api/v1/auth/session/activity", auth.sessionActivity)
	mux.HandleFunc("GET /api/v1/me/sessions", auth.listSessions)
	mux.HandleFunc("DELETE /api/v1/me/sessions/{id}", auth.revokeSession)
	mux.HandleFunc("POST /api/v1/me/sessions/revoke-others", auth.revokeOthers)
	mux.HandleFunc("POST /api/v1/me/sessions/revoke-all", auth.revokeAll)
	mux.HandleFunc("GET /api/v1/me/profile", auth.getProfile)
	mux.HandleFunc("GET /api/v1/profiles/{username}", auth.publicProfile)
	mux.HandleFunc("GET /api/v1/me/notification-preferences", auth.notificationPreferences)
	mux.HandleFunc("PUT /api/v1/me/notification-preferences", auth.updateNotificationPreference)
	mux.HandleFunc("PUT /api/v1/me/profile", auth.saveProfile)
	mux.HandleFunc("POST /api/v1/auth/password/forgot/link", auth.forgotPasswordLink)
	mux.HandleFunc("POST /api/v1/auth/password/reset/link/validate", auth.validatePasswordResetLink)
	mux.HandleFunc("POST /api/v1/auth/google/start", auth.googleStart)
	mux.HandleFunc("POST /api/v1/auth/google/complete", auth.googleComplete)

	mux.HandleFunc("GET /api/v1/me/teams", auth.listTeams)
	mux.HandleFunc("POST /api/v1/me/teams", auth.createTeam)
	mux.HandleFunc("GET /api/v1/me/teams/{id}", auth.getTeam)
	mux.HandleFunc("PUT /api/v1/me/teams/{id}", auth.updateTeamProfile)
	mux.HandleFunc("POST /api/v1/me/teams/{id}/transfer", auth.transferTeamOwnership)
	mux.HandleFunc("GET /api/v1/me/teams/{id}/members", auth.listTeamMembers)
	mux.HandleFunc("POST /api/v1/me/teams/{id}/invitations", auth.inviteTeamMember)
	mux.HandleFunc("GET /api/v1/me/team-invitations", auth.listOwnTeamInvitations)
	mux.HandleFunc("POST /api/v1/me/team-invitations/{id}/{action}", auth.respondTeamInvitation)
	mux.HandleFunc("DELETE /api/v1/me/teams/{id}/invitations/{invitationId}", auth.revokeTeamInvitation)
	mux.HandleFunc("PUT /api/v1/me/teams/{id}/members/{userId}", auth.changeTeamMemberRole)
	mux.HandleFunc("DELETE /api/v1/me/teams/{id}/members/{userId}", auth.removeTeamMember)
	mux.HandleFunc("POST /api/v1/me/teams/{id}/leave", auth.leaveTeam)
	mux.HandleFunc("POST /api/v1/me/teams/{id}/sessions/revoke", auth.revokeTeamSessions)
	mux.HandleFunc("POST /api/v1/me/teams/{id}/workspaces", auth.createTeamWorkspace)
	mux.HandleFunc("POST /api/v1/me/teams/{id}/delete", auth.deleteTeam)
	mux.HandleFunc("GET /api/v1/me/resources", auth.listOwnMaterials)
	mux.HandleFunc("GET /api/v1/me/resources/{resourceId}", auth.getOwnMaterial)
	mux.HandleFunc("DELETE /api/v1/me/resources/{resourceId}", auth.deleteOwnMaterial)
	mux.HandleFunc("GET /api/v1/me/workspaces/{id}/resources", auth.listWorkspaceMaterials)
	mux.HandleFunc("POST /api/v1/me/workspaces/{id}/resources", auth.createWorkspaceMaterial)
	mux.HandleFunc("GET /api/v1/me/workspaces/{id}/resources/{resourceId}", auth.getWorkspaceMaterial)
	mux.HandleFunc("PUT /api/v1/me/workspaces/{id}/resources/{resourceId}", auth.attachWorkspaceMaterial)
	mux.HandleFunc("DELETE /api/v1/me/workspaces/{id}/resources/{resourceId}", auth.detachWorkspaceMaterial)
	mux.HandleFunc("POST /api/v1/me/workspaces/{id}/resources/{resourceId}/notes", auth.addWorkspaceNote)
	mux.HandleFunc("DELETE /api/v1/me/workspaces/{id}/resources/{resourceId}/notes/{noteId}", auth.deleteWorkspaceNote)
	mux.HandleFunc("GET /api/v1/me/workspaces", auth.listWorkspaces)
	mux.HandleFunc("POST /api/v1/me/workspaces", auth.createWorkspace)
	mux.HandleFunc("GET /api/v1/me/workspaces/{id}", auth.getWorkspace)
	mux.HandleFunc("GET /api/v1/me/workspaces/{id}/settings", bindAuthHandler(auth, (*authService).getWorkspaceSettings))
	mux.HandleFunc("POST /api/v1/me/workspaces/{id}/access", auth.enterWorkspace)
	mux.HandleFunc("POST /api/v1/me/workspaces/{id}", auth.changeWorkspace)
	mux.HandleFunc("POST /api/v1/me/delete", auth.handleDeleteUser)
	mux.HandleFunc("GET /api/v1/me/security-history", auth.securityHistory)
	mux.HandleFunc("POST /api/v1/me/data/export", auth.exportAccountData)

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
