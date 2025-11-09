# syntax=docker/dockerfile:1.6

# Etapa de construcción para compilar el binario Go y las utilidades necesarias.
FROM golang:1.24 AS builder

# Definimos el directorio de trabajo donde colocaremos el código fuente.
WORKDIR /workspace

# Copiamos únicamente los archivos de dependencias para aprovechar la caché de módulos.
COPY go.mod go.sum ./

# Descargamos las dependencias declaradas en go.mod/go.sum.
RUN go mod download

# Copiamos el resto del código fuente dentro de la imagen de construcción.
COPY . .

# Compilamos el binario principal de la aplicación en modo estático y apto para Linux.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /workspace/bin/server .

# Construimos el binario de la herramienta de migraciones para ejecutarla en la etapa final.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /workspace/bin/migrate github.com/golang-migrate/migrate/v4/cmd/migrate

# Etapa de ejecución minimalista que contendrá únicamente lo necesario para correr la app.
FROM alpine:3.20 AS runtime

# Instalamos certificados y cliente de PostgreSQL para ejecutar pg_isready en el entrypoint.
RUN apk add --no-cache ca-certificates postgresql-client

# Definimos el directorio donde vivirá la aplicación dentro de la imagen final.
WORKDIR /app

# Copiamos el binario principal compilado en la etapa builder.
COPY --from=builder /workspace/bin/server /app/server

# Copiamos el binario de migraciones para ejecutarlo antes de iniciar el servicio.
COPY --from=builder /workspace/bin/migrate /app/migrate

# Copiamos los archivos de migraciones SQL utilizados por golang-migrate.
COPY db/migrations /app/db/migrations

# Copiamos el script de entrada que orquesta espera de la base, migraciones y arranque.
COPY docker/app-entrypoint.sh /app/app-entrypoint.sh

# Asignamos permisos de ejecución al script de entrada.
RUN chmod +x /app/app-entrypoint.sh

# Exponemos el puerto HTTP utilizado por el servidor Fiber.
EXPOSE 8080

# Configuramos el entrypoint para ejecutar el script personalizado cuando arranca el contenedor.
ENTRYPOINT ["/app/app-entrypoint.sh"]

