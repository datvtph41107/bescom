.PHONY: server app-dev app-build
server:
	go run ./cmd/bescom
app-dev:
	cd app && npm run dev
app-build:
	cd app && npm run build
