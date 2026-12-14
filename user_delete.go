package main

import (
	"context"
	"errors"
	"net/http"

	db "github.com/datvtph41107/bescom/db/sqlc"
)

type deleteUserRequest struct {
	CurrentPassword string `json:"currentPassword"`
	ConfirmEmail    string `json:"confirmEmail"`
}

func (a *authService) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	var req deleteUserRequest
	if !readAuthJSON(w, r, &req) {
		return
	}
	req.ConfirmEmail = normalizeEmail(req.ConfirmEmail)
	if !validCurrentPassword(req.CurrentPassword) || !validEmail(req.ConfirmEmail) {
		writeStatus(w, http.StatusBadRequest, "invalid_request")
		return
	}
	hash, ok := a.securityActor(w, r, "delete_account")
	if !ok {
		return
	}
	defer func() { <-a.work }()

	var email string
	active, err := a.sessionTx(r, hash, func(ctx context.Context, q *db.Queries, session db.UserSession) error {
		var err error
		email, err = a.deleteUser(ctx, q, session.UserID, req)
		return err
	})
	if err != nil {
		writeRequestError(w, "delete account", err)
		return
	}
	if !active {
		writeStatus(w, http.StatusUnauthorized, "invalid_session")
		return
	}
	a.notifyAccountChange(r.Context(), email, "account_deleted")
	authJSON(w, http.StatusOK, struct {
		Status         string `json:"status"`
		SignInRequired bool   `json:"signInRequired"`
	}{Status: "account_deleted", SignInRequired: true})
}

// deleteUser runs inside an authenticated session transaction.
func (a *authService) deleteUser(ctx context.Context, q *db.Queries, userID int64, req deleteUserRequest) (string, error) {
	user, err := q.GetUserByID(ctx, userID)
	if err != nil {
		return "", err
	}
	if user.Email != req.ConfirmEmail {
		return "", requestProblem(http.StatusBadRequest, "confirmation_email_mismatch")
	}
	if !user.PasswordHash.Valid {
		return "", requestProblem(http.StatusConflict, "password_not_set")
	}
	if !verifyPassword(req.CurrentPassword, user.PasswordHash.String) {
		return "", requestProblem(http.StatusUnauthorized, "invalid_credentials")
	}

	// Invitation creation uses the same user row lock before adding a reference.
	if _, err := q.LockUserByID(ctx, userID); err != nil {
		return "", err
	}
	responsibleForTeam, err := q.HasTeamResponsibilities(ctx, userID)
	if err != nil {
		return "", err
	}
	if responsibleForTeam {
		return "", requestProblem(http.StatusConflict, "leave_teams_before_deletion")
	}
	cleanupAllowed, err := q.DeletePersonalWorkspaceData(ctx, userID)
	if err != nil {
		return "", err
	}
	if !cleanupAllowed {
		return "", requestProblem(http.StatusConflict, "account_data_resolution_required")
	}

	if err := a.recordAccountDeletionGuards(ctx, q, user); err != nil {
		return "", err
	}
	if err := q.DeleteTeamInvitationsForUser(ctx, userID); err != nil {
		return "", err
	}
	// OAuth requests use the session hash to find the owning user.
	if err := q.DeleteAccountOAuthRequests(ctx, userID); err != nil {
		return "", err
	}
	if err := q.DeletePasswordResetLink(ctx, userID); err != nil {
		return "", err
	}
	if err := q.DeleteEmailVerification(ctx, user.Email); err != nil {
		return "", err
	}
	if err := q.DeleteAccountOAuthMappings(ctx, userID); err != nil {
		return "", err
	}
	if err := q.DeleteAccountProfile(ctx, userID); err != nil {
		return "", err
	}
	if err := q.DeleteAccountSessions(ctx, userID); err != nil {
		return "", err
	}
	if err := q.DeleteSignInBrowsers(ctx, userID); err != nil {
		return "", err
	}

	deletedUsers, err := q.DeleteUser(ctx, userID)
	if err != nil {
		return "", err
	}
	if deletedUsers != 1 {
		return "", errors.New("account deletion did not delete exactly one identity")
	}
	if err := q.DeleteVerifiedRegistrationsByUserID(ctx, userID); err != nil {
		return "", err
	}
	if err := q.DeleteNotificationPreferencesByUserID(ctx, userID); err != nil {
		return "", err
	}
	if err := q.RecordSecurityEvent(ctx, db.RecordSecurityEventParams{UserID: userID, Event: "account.deleted"}); err != nil {
		return "", err
	}
	return user.Email, nil
}
