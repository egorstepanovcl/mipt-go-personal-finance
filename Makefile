-include .env
export
.PHONY: build test proto migrate-up migrate-down compose-up compose-down logs
build:
	cd services/ledger && go build -o ../../bin/ledger ./cmd/ledger
	cd services/gateway && go build -o ../../bin/gateway .
test:
	cd services/ledger && go test ./...
	cd services/gateway && go test ./...
proto:
	docker run --rm -v "$(CURDIR):/src" -w /src golang:1.27-alpine sh scripts/proto.sh
migrate-up:
	cd services/ledger && go run ./cmd/goose up
migrate-down:
	cd services/ledger && go run ./cmd/goose down
compose-up:
	docker compose up -d --wait db redis
	$(MAKE) migrate-up
	docker compose up -d --build --wait ledger gateway
compose-down:
	docker compose down
logs:
	docker compose logs -f gateway ledger db
