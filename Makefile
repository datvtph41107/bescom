# Defaults
.DEFAULT_GOAL := server

BINARY        ?= bin/bescom
APP_DIR       ?= app
MIGRATION_DIR ?= db/migrations
STEPS         ?= 1

# Only database migration commands need Make to read DATABASE_URL.
ifneq ($(filter migrateup migrateup1 migratedown migratedown1 migratev,$(MAKECMDGOALS)),)
-include .env
endif

# Backend
server: sqlc
	go run .

build: sqlc
	go build -o $(BINARY) .

sqlc:
	sqlc generate
	# Remove stale generated files from retired or renamed SQL sources.
	rm -f db/sqlc/email_verifications.sql.go db/sqlc/password_reset_links.sql.go db/sqlc/email_change_requests.sql.go db/sqlc/sessions.sql.go db/sqlc/reauthentication_proofs.sql.go db/sqlc/security_events.sql.go db/sqlc/notification_preferences.sql.go db/sqlc/sign_in_browsers.sql.go db/sqlc/workspace.sql.go
	rm -f db/sqlc/mfa_key_lifecycle.sql.go db/sqlc/mfa_login_proofs.sql.go db/sqlc/mfa_verification_budgets.sql.go db/sqlc/pending_totp_enrollments.sql.go db/sqlc/totp_recovery_codes.sql.go db/sqlc/user_totp_credentials.sql.go

# Database
migrate:
	migrate create -ext sql -dir $(MIGRATION_DIR) -seq $(name)

migrateup:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL required" >&2; exit 1; }
	@migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose up

migrateup1:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL required" >&2; exit 1; }
	@migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose up 1

migratedown:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL required" >&2; exit 1; }
	@migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose down $(STEPS)

migratedown1:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL required" >&2; exit 1; }
	@migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose down 1

migratev:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL required" >&2; exit 1; }
	@migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" version

# Frontend
app-dev:
	cd $(APP_DIR) && npm run dev

app-build:
	cd $(APP_DIR) && npm run build

install:
	cd $(APP_DIR) && npm install

# Infrastructure
infra-up:
	docker compose up -d --wait

infra-down:
	docker compose down

.PHONY: server build sqlc migrate migrateup migrateup1 migratedown migratedown1 migratev app-dev app-build install infra-up infra-down
