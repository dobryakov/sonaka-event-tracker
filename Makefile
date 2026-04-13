# Все цели вызывают только docker compose (см. README).

.PHONY: up down go-tidy go-test go-build send-event

up:
	docker compose up --build

down:
	docker compose down

go-tidy:
	docker compose --profile tools run --rm go-dev go mod tidy

go-test:
	docker compose --profile tools run --rm go-dev go test ./...

go-build:
	docker compose --profile tools run --rm go-dev go build -o /workspace/server/bin/ingest ./cmd/ingest

send-event:
	docker compose --profile tools run --rm php-client
