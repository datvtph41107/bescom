# API inventory — inherited web client, not an implemented server

Source: app/src/services/*.ts, app/src/core/http/api.ts and app/src/config/http.config.ts. Prefix /api/v1. Header names X-Bescom-Session and X-Bescom-Transport are candidate wire contracts, not proof of identity; server must derive and validate session from authenticated transport. All below are pending backend review, not acceptance. /health is liveness; /ready returns 503 until product dependencies are implemented.

| Owner | Method and candidate path (relative to /api/v1) |
|---|---|
| auth | POST /auth/register, /auth/register/resend, /auth/register/verify, /auth/register/verify/link, /auth/register/status |
| auth | POST /auth/login, /auth/reauth, /auth/password/forgot, /auth/password/reset, /auth/password/reset/link/validate |
| auth | POST /auth/google/start, /auth/google/complete |
| session | GET /auth/browser-sessions, /auth/session; POST /auth/logout, /auth/session/activity |
| session | DELETE /me/sessions/{id}; POST /me/sessions/revoke-others, /me/sessions/revoke-all |
| account | GET /me/profile, /me/sign-in-methods; PUT /me/profile |
| account | POST /me/delete, /me/data/export, /me/sign-in-methods/google/unlink |
| account | POST /me/email/change/reauth, /me/email/change/request, /me/email/change/verify, /me/password/change |
| MFA | POST /auth/mfa/complete; GET /me/mfa |
| MFA | POST /me/mfa/enroll/start, /me/mfa/enroll/confirm, /me/mfa/enroll/cancel, /me/mfa/recovery/regenerate, /me/mfa/disable |
| workspace | GET /me/workspaces, /me/workspaces/{id}; POST /me/workspaces, /me/workspaces/{id}/access, /me/workspaces/{id}, /me/workspace-invitations/{id} |
| notifications | PUT /me/notification-preferences |
| public profile | GET /profiles/{username} |

Review each against actual requirements, request and response schemas, authorization, transactions, error codes, idempotency, storage lifecycle and tests. Occupation options and legacy team wire kind are provisional; do not design server schemas solely to accommodate old UI. Do not connect to the source project's backend or reuse credentials.

DB01.02-B supersedes any historical MFA route inventory. The feature and its live contracts are removed; email OTP, Google OAuth, password recovery and password-based reauthentication remain. Verify current routes against router.go.

## RDB.03.05-B.04 — superseding Team/Workspace contract
- GET /api/v1/me/workspaces: {workspaces, teams, invitations}; invitations refer to Team ID, not Workspace ID. POST creates personal only.
- GET /api/v1/me/workspaces/{id}: {workspace:{ownerUserID,ownerTeamID,...},role,teamAccessExpiresAt?}; POST supports rename and password-confirmed personal delete only; POST /access checks Team authority plus existing grant rules.
- GET /api/v1/me/teams/{id}: {team,workspaces,members,invitations}; owner-only outgoing invitations. Team ID independent from Workspace ID.
- Team create/profile/transfer/delete/membership/invitations/leave endpoints own collective operations; POST /api/v1/me/teams/{id}/sessions/revoke revokes actor's grants for that Team. Retired /me/workspace-invitations/{id} and legacy workspace governance actions are removed. See team-collaboration.md. Source only; runtime not verified.

## Settings boundary (ST-01–10)
GET /api/v1/me/workspaces/{id}/settings returns authorized metadata and optional current working grant deadline, never issues a grant. Existing POST /me/workspaces/{id} metadata mutations require owner role, personal delete retains password check. Existing GET working workspace and /access retain grant checks. No migration.
