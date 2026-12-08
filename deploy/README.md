# Bescom deployment candidate — not validated

The migrated Caddy and systemd templates are development/staging candidates only. Do not deploy them or promote main automatically. The inherited application explicitly rejects APP_ENV=production until database integrity and operational acceptance are restored.

- Run the service as a dedicated bescom user; install the binary at /opt/bescom/bin/bescom. Set the working directory and secret file as in bescom.service. Never use BDSPro credentials, keys, session state, database or release roots.
- Configure BESCOM_DOMAIN and BESCOM_FRONTEND_DIR in Caddy's environment. Use only a completed app/dist release outside the source checkout; same-origin API proxy to 127.0.0.1:8080. Configure an explicit HTTPS FRONTEND_URL, exact trusted proxy IP, authenticated TLS SMTP and independent Google OAuth client/callback when using deployed dev.
- Use an independently provisioned PostgreSQL database and apply the paired migrations explicitly. Do not force migration state or downgrade against an existing database. The binary checks its embedded migration version and clean state. Database integrity, backup/restore, ingress and rights must be reviewed before release.
- Generate independent AUTH_OTP_KEY and MFA_TOTP_KEY locally. Preserve old MFA keys only for Bescom's own retained encrypted records/backups. Never commit secrets. MFA enrollment remains opt-in.
- Use deploy/publish-frontend.sh with an isolated release root; review Caddy syntax, cache/security headers, rollback and retention before exposure. No release has been executed.
- Verify Go build, sqlc drift, clean-database migration, browser auth/session, OAuth, mail delivery, account and workspace authority before acceptance. See ../docs/engineering/migration.md for status.
