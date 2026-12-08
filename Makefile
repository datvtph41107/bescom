BINARY := bin/bescom
MIGRATION_DIR := db/migrations
# Migration commands may use local .env or an explicitly supplied DATABASE_URL.
ifneq ($(filter migrateup migrateup1 migratedown1 migratev,$(MAKECMDGOALS)),)
-include .env
endif

.DEFAULT_GOAL := server

sqlc:
	bash scripts/sqlc.sh generate

sqlc-check:
	bash scripts/sqlc.sh check

migrate:
	migrate create -ext sql -dir $(MIGRATION_DIR) -seq $(name)

migrateup:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL required" >&2; exit 1; }
	@migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose up

migrateup1:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL required" >&2; exit 1; }
	@migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose up 1

migratedown1:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL required" >&2; exit 1; }
	@migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose down 1

migratev:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL required" >&2; exit 1; }
	@migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" version

build:
	go build -o $(BINARY) ./cmd/bescom

server:
	go run ./cmd/bescom

app-dev:
	cd app && npm run dev

app-build:
	cd app && npm run build

infra-up:
	docker compose up -d --wait

infra-down:
	docker compose down

.PHONY: sqlc sqlc-check migrate migrateup migrateup1 migratedown1 migratev build server app-dev app-build infra-up infra-down
