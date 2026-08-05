DB_URL ?= postgres://postgres:postgres@127.0.0.1:5433/sso_management?sslmode=disable

run:
	go run ./cmd/main.go

build:
	go build -o ./bin/main ./cmd/main.go

clean:
	go mod tidy && rm -rf bin/*

test:
	go test ./...

db-up:
	docker compose up -d postgres
	@until docker compose exec -T postgres pg_isready -U postgres -d sso_management >/dev/null 2>&1; do sleep 1; done
	@echo "postgres ready on 127.0.0.1:5433"

db-down:
	docker compose down

migrate-up:
	migrate -path ./migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path ./migrations -database "$(DB_URL)" down 1

# Testcontainers starts and migrates an isolated Postgres for this suite.
test-integration:
	go test -tags=integration -count=1 ./test/...

.PHONY: run build clean test db-up db-down migrate-up migrate-down test-integration
