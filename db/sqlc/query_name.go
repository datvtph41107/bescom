package db

// BoundBrowserSessionOperation is shared by session transport and the pgx tracer.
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
