BINARY := bin/bescom
MIGRATIONS := db/migrations

# Pinned, so every machine generates the same code. No C compiler is needed.
SQLC := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0

.DEFAULT_GOAL := server

build:
	mkdir -p $(dir $(BINARY))
	go build -o $(BINARY) .

server:
	go run . web

test:
	go test ./...

# Every test uses its own schema and drops it, so existing data stays untouched.
test-db: need-database-url
	BESCOM_TEST_DATABASE_URL="$(DATABASE_URL)" go test -count=1 ./...

# Run after changing db/migrations or db/query, then commit db/sqlc.
sqlc:
	$(SQLC) generate

# Fails when db/sqlc does not match the SQL.
sqlc-check:
	$(SQLC) diff

migrate:
	migrate create -ext sql -dir $(MIGRATIONS) -seq -digits 6 $(name)

migrateup: need-database-url
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" up

migratedown1: need-database-url
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" down 1

migratev: need-database-url
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" version

# No default: these commands change whichever database the URL names.
need-database-url:
	@test -n "$(DATABASE_URL)" || { echo "Set DATABASE_URL, for example postgres://root:secret@127.0.0.1:5432/bescom?sslmode=disable" >&2; exit 1; }

.PHONY: build server test test-db sqlc sqlc-check migrate migrateup migratedown1 migratev need-database-url
