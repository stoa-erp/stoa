.PHONY: help run-backend build-backend test lint fmt compose-up compose-down

help:
	@echo "Stoa development commands:"
	@echo "  make run-backend    Run the Go backend server locally"
	@echo "  make build-backend  Build backend binary to ./bin/stoa"
	@echo "  make test           Run all Go unit tests with race detector"
	@echo "  make fmt            Format Go code"
	@echo "  make compose-up     Start self-hosted stack (PG + RustFS + Stoa + Caddy)"
	@echo "  make compose-down   Stop self-hosted stack"

run-backend:
	cd backend && go run ./cmd/stoa

build-backend:
	mkdir -p bin
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../bin/stoa ./cmd/stoa

test:
	cd backend && go test -race -v ./...

fmt:
	cd backend && gofmt -s -w .

compose-up:
	docker compose --env-file .env -f deploy/docker-compose.yml up -d --build

compose-down:
	docker compose --env-file .env -f deploy/docker-compose.yml down
