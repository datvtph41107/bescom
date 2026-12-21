package db

import (
	"strings"
	"sync"
)

// BoundBrowserSessionOperation labels both pool acquisition and SQL tracing.
const BoundBrowserSessionOperation = "GetBoundBrowserSession"

const sessionUserOperation = "GetSessionUser"

// QueryName returns only fixed diagnostic labels. Match the generated statements
// actually used by Workspace Settings, never arbitrary SQL or a caller's comment.
func QueryName(sql string) string {
	switch sql {
	case getBoundBrowserSession:
		return BoundBrowserSessionOperation
	case getSessionUser:
		return sessionUserOperation
	case getActiveSession:
		return "GetActiveSession"
	case serializeIdentityChangeSQL:
		return "SerializeIdentityChange"
	case getWorkspaceTeamID:
		return "GetWorkspaceTeamID"
	case lockTeam:
		return "LockTeam"
	case lockWorkspace:
		return "LockWorkspace"
	case getWorkspaceRole:
		return "GetWorkspaceRole"
	case getWorkspaceKind:
		return "GetWorkspaceKind"
	case getWorkspaceView:
		return "GetWorkspaceView"
	case getActiveWorkspaceGrantDeadline:
		return "GetActiveWorkspaceGrantDeadline"
	case "begin":
		return "begin"
	case "commit":
		return "commit"
	case "rollback":
		return "rollback"
	default:
		return "other"
	}
}

// QueryLogSQL only returns templates from the binary, never the caller's SQL.
// An exact match is required even for a valid-looking sqlc name comment.
func QueryLogSQL(sql string) (operation, statement string) {
	if entry, ok := logStatements()[sql]; ok {
		return entry.name, entry.text
	}
	return "other", ""
}

type logStatement struct{ name, text string }

// Build once on first use of LOG_SQL. Review new templates before adding them:
// constants must not contain credentials, and whitespace is folded for display.
var logStatements = sync.OnceValue(func() map[string]logStatement {
	statements := map[string]logStatement{
		"begin":                    {"begin", "BEGIN"},
		"commit":                   {"commit", "COMMIT"},
		"rollback":                 {"rollback", "ROLLBACK"},
		serializeIdentityChangeSQL: {"SerializeIdentityChange", serializeIdentityChangeSQL},
	}
	for _, query := range []string{
		accountDeletionGuardActive, purgeAccountDeletionGuards, putAccountDeletionGuard,
		getOwnAccountExport, purgeAuthRateLimits, reserveAuthRateLimit, bindBrowserContext,
		getBoundBrowserCandidate, getBoundBrowserSession, getBrowserContextSession,
		consumeGoogleOAuthRequest, createGoogleOAuthRequest, deleteAccountOAuthRequests,
		deleteExpiredGoogleOAuthRequests, purgeGoogleOAuthRequests, deletePersonalWorkspaceData,
		countOwnResources, createOwnedResource, deleteUnusedOwnedResource, getOwnResource,
		listOwnResources, consumeReauthenticationProof, deleteUserReauthenticationProofs,
		issueReauthenticationProof, purgeReauthenticationProofs, acceptTeamInvitation,
		consumeTeamInvitation, deleteTeamInvitationsForUser, getInvitationTeam, listOwnTeamInvitations,
		listTeamInvitations, purgeTeamInvitations, putTeamInvitation, revokeAllTeamInvitations,
		revokeTeamInvitation, addFormerTeamOwner, changeTeamMemberRole, getTeamRole,
		hasTeamResponsibilities, listTeamMembers, lockTeam, removeTeamMember, createTeamWorkspace,
		deleteTeamFoundationWorkspaces, getWorkspaceTeamID, listOwnedWorkspaceIDs, listTeamWorkspaces,
		canDeleteTeam, createTeam, deleteEmptyTeam, getUserTeam, listUserTeams, lockOwnedTeam,
		transferTeamOwner, updateCanonicalTeamProfile, deleteUserEmailChangeRequests,
		getEmailChangeRequest, purgeEmailChangeRequests, updateUserEmail, upsertEmailChangeRequest,
		deleteNotificationPreferencesByUserID, listNotificationPreferences, upsertNotificationPreference,
		createOAuthAccount, deleteAccountOAuthMappings, deleteGoogleAccountWithPassword, getOAuthAccount,
		getSignInMethods, getUserOAuthAccount, deletePasswordResetLink, getPasswordResetLink,
		purgePasswordResetLinks, upsertPasswordResetLink, deleteAccountProfile, getProfileSnapshot,
		getPublicProfile, getUserProfile, updateProfileDetails, updateUserDisplayName, upsertUserProfile,
		completeEmailVerification, createEmailVerification, deleteEmailVerification,
		deleteVerifiedRegistrationsByUserID, getEmailVerification, incrementEmailVerificationAttempts,
		purgeEmailVerifications, renewEmailVerification, getOwnSecurityHistory, purgeSecurityEvents,
		recordSecurityEvent, createSession, deleteAccountSessions, getActiveSession, getSessionByToken,
		getSessionUser, listActiveSessions, purgeSessions, revokeOtherSessions, revokeSessionByID,
		revokeUserSessions, touchSession, deleteSignInBrowsers, purgeSignInBrowsers, recordSignInBrowser,
		assignUsername, canRecoverGoogleAutoLink, createVerifiedUser, deleteUser, disableGoogleAutoLink,
		getUserByEmail, getUserByID, getUserByUsername, lockUserByID, updateUserPassword,
		countResourceNotes, createWorkspaceNote, deleteOwnWorkspaceNote, attachOwnedResource,
		countWorkspaceResources, detachWorkspaceResource, getWorkspaceResource, getWorkspaceResourceBody,
		listWorkspaceResources, getActiveWorkspaceGrantDeadline, issueWorkspaceGrant,
		revokeWorkspaceUserGrants, createPersonalWorkspace, deletePersonalWorkspace, getWorkspaceKind,
		getWorkspaceRole, getWorkspaceView, listUserWorkspaces, lockWorkspace, renameWorkspace,
	} {
		header, body, ok := strings.Cut(query, "\n")
		label, valid := strings.CutPrefix(header, "-- name: ")
		name, _, named := strings.Cut(label, " ")
		if ok && valid && named {
			statements[query] = logStatement{name, strings.Join(strings.Fields(body), " ")}
		}
	}
	return statements
})
