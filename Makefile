BINARY := bin/bescom

.DEFAULT_GOAL := server

build:
	mkdir -p $(dir $(BINARY))
	go build -o $(BINARY) .

server:
	go run . web

test:
	go test . ./cmd ./modules/setting ./routers/...

.PHONY: build server test
