## GuineaMobile Backend

Servicio HTTP escrito en Go que implementa una arquitectura Hexagonal con CQRS, soporte multi-tenant y publicación de eventos. Expone endpoints para crear y consultar usuarios, además de autenticación básica.

### Requisitos
- Go 1.24 o superior
- Docker 26+ y Docker Compose v2
- Make (opcional pero recomendado)

### Instalación rápida
```bash
git clone https://github.com/GuineaMobile/backend-init.git
cd backend-init
cp config/env.sample .env  # ajusta credenciales si lo necesitas
```

### Levantar el entorno completo
```bash
make up          # compila la imagen y arranca app + postgres + rabbitmq
make logs        # sigue los logs del servicio HTTP
make down        # detiene y elimina los contenedores
```

Los servicios expuestos por defecto:
- API HTTP: `http://localhost:8080`
- Postgres: `localhost:5432` (`postgres/postgres`, DB `hexagonal`)
- RabbitMQ: AMQP `localhost:5939`, panel web `http://localhost:15672` (guest/guest)

### Ejecución local sin Docker
```bash
go run ./...
```
La aplicación lee configuración desde variables de entorno o `.env`. Ajusta `DATABASE_URL` para apuntar a tu instancia local.

### Migraciones
```bash
make migrate-up          # aplica migraciones pendientes
make migrate-down        # revierte la última migración
make migrate-create name=create_table_example
```

### Pruebas y cobertura
```bash
make test                # go test ./...
make test-cover          # go test ./... -cover
go test ./... -coverpkg=./... -coverprofile=coverage.out
go tool cover -func=coverage.out   # muestra el porcentaje global
go tool cover -html=coverage.out -o coverage.html
```

### Linter y formato
```bash
make lint
make fmt
```

### Endpoints principales
```bash
# Crear usuario (recordatorio: headers obligatorios)
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -H "X-Tenant-Id: public" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{"name":"Ada Lovelace","email":"ada@example.com","password":"Segura!","display_name":"Ada"}'

# Obtener usuario
curl http://localhost:8080/users/<user_id> \
  -H "X-Tenant-Id: public"

# Login básico
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Tenant-Id: public" \
  -d '{"email":"ada@example.com","password":"Segura!"}'
```

### Feature flags y multi-tenant
- Cada petición debe enviar `X-Tenant-Id`; por defecto existe el tenant `public`.
- La bandera `display_name` se gestiona por tenant en la tabla `feature_flags`:
```sql
INSERT INTO feature_flags (tenant_id, name, enabled)
VALUES ('public', 'display_name', true)
ON CONFLICT (tenant_id, name) DO UPDATE SET enabled = EXCLUDED.enabled;
```

### Estructura de carpetas
- `app/contexts`: capas de dominio/aplicación/infraestructura por bounded context.
- `app/shared`: middlewares, config, logger, servidor HTTP.
- `docs/adr`: decisiones de arquitectura.
- `docs/`: diagramas y guías complementarias.
- `db/migrations`: migraciones SQL.
- `docker/`: scripts auxiliares para contenedores.

### Contribución
1. Fork y rama `feature/<descripcion>`.
2. Ejecuta `make fmt`, `make lint`, `make test`.
3. Adjunta resultados de cobertura (`go tool cover -func`).
4. Envía PR con resumen y referencias a ADRs si introduces cambios arquitectónicos.

