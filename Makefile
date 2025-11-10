APP_NAME=app
DOCKER_COMPOSE?=docker compose
DATABASE_URL?=postgres://postgres:postgres@localhost:5432/hexagonal?sslmode=disable
MIGRATIONS_DIR?=db/migrations

.PHONY: up down logs test test-cover lint fmt tidy migrate-up migrate-down migrate-create run

up:
	$(DOCKER_COMPOSE) up --build -d

down:
	$(DOCKER_COMPOSE) down --remove-orphans

logs:
	$(DOCKER_COMPOSE) logs -f $(APP_NAME)

test:
	go test ./...

test-cover:
	go test ./... -cover

lint:
	golangci-lint run ./...

fmt:
	gofmt -w $$(go list -f '{{.Dir}}' ./...)

tidy:
	go mod tidy

migrate-up:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate -database "$(DATABASE_URL)" -path "$(MIGRATIONS_DIR)" up

migrate-down:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate -database "$(DATABASE_URL)" -path "$(MIGRATIONS_DIR)" down

migrate-create:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate create -ext sql -dir "$(MIGRATIONS_DIR)" $(name)

run:
	go run ./...

