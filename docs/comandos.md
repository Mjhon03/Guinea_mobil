# Guía de Comandos Útiles

## Flujo principal con Docker
- `make up`  
  Reconstruye la imagen y levanta aplicación, base de datos y RabbitMQ en segundo plano.
- `docker compose logs app`  
  Muestra en tiempo real lo que hace la aplicación dentro del contenedor.
- `docker compose down --remove-orphans`  
  Detiene y elimina los contenedores y redes generados por la pila.

## Pruebas y calidad
- `go test ./...`  
  Ejecuta toda la batería de pruebas sin mostrar cobertura.
- `go test -count=1 ./app/contexts/users/domain -cover`  
  Fuerza la ejecución sin caché y calcula la cobertura del dominio de usuarios.
- `go test ./... -run TestCreateUserHandlerHandleIdempotent -count=1`  
  Permite repetir solo la prueba de idempotencia de la capa de aplicación.
- `golangci-lint run ./...`  
  Ejecuta el conjunto de linters (requiere tener instalada la herramienta en la máquina).

## Migraciones y base de datos
- `make migrate-up`  
  Aplica todas las migraciones pendientes a la base de datos indicada por `DATABASE_URL`.
- `make migrate-down`  
  Revierte la última migración aplicada (útil para inspeccionar cambios recientes).
- `psql postgresql://postgres:postgres@localhost:5432/hexagonal`  
  Abre una consola de PostgreSQL para comprobar datos de manera manual.

## DX y utilitarios
- `make fmt`  
  Formatea todos los archivos Go usando `gofmt`.
- `make tidy`  
  Sincroniza `go.mod` y `go.sum`, eliminando dependencias no utilizadas.
- `go run ./cmd/migrations/main.go` (si se crea un comando específico a futuro)  
  Plantilla para correr herramientas internas desde el repositorio.

