
SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

BINARY := $(CURDIR)/bin/bescom-dev-mcp

.DEFAULT_GOAL := run

.PHONY: setup build test race init doctor run

setup:
	go mod tidy

build:
	mkdir -p bin
	go build -o "$(BINARY)" .

test:
	go test -v ./...

race:
	CGO_ENABLED=1 go test -race -v ./...

init: build
	@set -a; source .env; set +a; \
	tunnel-client init \
		--sample sample_mcp_stdio_local \
		--profile "$$TUNNEL_PROFILE" \
		--tunnel-id "$$CONTROL_PLANE_TUNNEL_ID" \
		--mcp-command "\"$(BINARY)\" -root \"$$PROJECTS_ROOT\""

doctor:
	@set -a; source .env; set +a; \
	tunnel-client doctor \
		--profile "$$TUNNEL_PROFILE" \
		--explain

run: build
	@set -a; source .env; set +a; \
	tunnel-client run \
		--profile "$$TUNNEL_PROFILE"
