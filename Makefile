BINARY := bin/bescom
VERSION ?= development
TAGS ?=
LDFLAGS += -X "main.Version=$(VERSION)" -X "main.Tags=$(TAGS)"
MIGRATION_DIR := db/migrations

include .env

.DEFAULT_GOAL := server

sqlc:
	sqlc generate

createdb:
	docker compose exec postgres createdb --username=root --owner=root bescom

dropdb:
	docker compose exec postgres dropdb --username=root bescom

migrate:
	migrate create -ext sql -dir $(MIGRATION_DIR) -seq $(name)

migrateup:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose up

migrateup1:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose up 1

migratedown:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose down

migratedown1:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" -verbose down 1

migratev:
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" version

build: sqlc
	go build -tags '$(TAGS)' -ldflags '$(LDFLAGS)' -o $(BINARY) .

server: sqlc
	go run .

.PHONY: sqlc migrate migrateup migrateup1 migratedown migratedown1 migratev build server
