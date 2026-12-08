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
