# Nombre del servicio declarado en docker-compose.yml para seguir los logs.
APP_NAME=app
# Permite sobreescribir el binario de docker compose si fuese necesario.
DOCKER_COMPOSE?=docker compose
# URL de la base de datos utilizada por las tareas locales de migración.
DATABASE_URL?=postgres://postgres:postgres@localhost:5432/hexagonal?sslmode=disable
# Directorio en donde residen las migraciones SQL del proyecto.
MIGRATIONS_DIR?=db/migrations

# Declaramos los objetivos que no generan archivos para evitar ejecuciones redundantes.
.PHONY: up down logs test test-cover lint fmt tidy migrate-up migrate-down migrate-create run

# Objetivo que construye las imágenes y levanta la pila dockerizada.
up:
	$(DOCKER_COMPOSE) up --build -d

# Objetivo que detiene y elimina la pila levantada con docker compose.
down:
	$(DOCKER_COMPOSE) down --remove-orphans

# Objetivo que sigue los logs del servicio principal declarado en APP_NAME.
logs:
	$(DOCKER_COMPOSE) logs -f $(APP_NAME)

# Objetivo que ejecuta todas las pruebas unitarias y de integración en Go.
test:
	go test ./...

# Objetivo que ejecuta las pruebas incluyendo el reporte de cobertura.
test-cover:
	go test ./... -cover

# Objetivo que ejecuta el linter configurado para el proyecto.
lint:
	golangci-lint run ./...

# Objetivo que formatea todo el código fuente con gofmt.
fmt:
	gofmt -w $$(go list -f '{{.Dir}}' ./...)

# Objetivo que sincroniza go.mod y go.sum con las dependencias utilizadas.
tidy:
	go mod tidy

# Objetivo que aplica migraciones en sentido ascendente usando golang-migrate.
migrate-up:
	go run github.com/golang-migrate/migrate/v4/cmd/migrate -database "$(DATABASE_URL)" -path "$(MIGRATIONS_DIR)" up

# Objetivo que revierte migraciones aplicadas en orden inverso.
migrate-down:
	go run github.com/golang-migrate/migrate/v4/cmd/migrate -database "$(DATABASE_URL)" -path "$(MIGRATIONS_DIR)" down

# Objetivo que crea nuevos archivos de migración up/down con el nombre indicado.
migrate-create:
	go run github.com/golang-migrate/migrate/v4/cmd/migrate create -ext sql -dir "$(MIGRATIONS_DIR)" $(name)

# Objetivo que ejecuta la aplicación localmente sin necesidad de Docker.
run:
	go run ./...

