.DEFAULT_GOAL := build
VERSION ?= development
TAGS ?=
BINARY := bin/bescom
LDFLAGS := -X "main.Version=$(VERSION)" -X "main.Tags=$(TAGS)"
.PHONY: build debug run test race vet deps

build:
	go build -buildvcs=false -tags '$(TAGS)' -ldflags '$(LDFLAGS)' -o $(BINARY) .

debug:
	go build -buildvcs=false -gcflags='all=-N -l' -tags '$(TAGS)' -ldflags '$(LDFLAGS)' -o $(BINARY)-debug .

run:
	go run -buildvcs=false -tags '$(TAGS)' -ldflags '$(LDFLAGS)' .

test:
	go test -buildvcs=false -count=1 ./...

race:
	go test -buildvcs=false -race -count=1 ./...

vet:
	go vet -buildvcs=false ./...

deps:
	go list -buildvcs=false -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' .

.PHONY: check-deps
check-deps:
	@set -eu; deps="$$(go list -buildvcs=false -deps .)"; \
	if printf '%s\n' "$$deps" | grep -E '^(net/http$$|github.com/(jackc/|go-chi/|datvtph41107/bescom/(db|api|routers|services)(/|$$)))'; then \
	  echo 'Unexpected backend dependency in binary' >&2; exit 1; \
	fi; echo 'PASS: isolated startup dependency graph'
