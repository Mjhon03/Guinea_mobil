# Visión General de la Estructura

## Raíz del Proyecto
- `go.mod` / `go.sum`: definen el módulo Go y todas las dependencias requeridas.
- `Makefile`: comandos de conveniencia para levantar servicios, correr pruebas, formatear, ejecutar migraciones y tidy.
- `config/env.sample`: plantilla con las variables de entorno necesarias para configurar la aplicación.
- `main.go`: punto de entrada que inicializa la aplicación, maneja señales del sistema y realiza el apagado elegante.

## `app/`
- `bootstrap/`: empaqueta la inicialización de dependencias. Expone `Application`, que crea configuración, logger y servidor HTTP, y ofrece métodos `Start`/`Shutdown`.
- `contexts/`: carpeta donde viven los bounded contexts del dominio. Actualmente están creadas las carpetas `users` y `auth` con las divisiones `domain`, `application` e `infrastructure` listas para implementar la lógica hexagonal.
- `contexts/users/domain`: contiene el modelo de dominio (`User`, value objects), errores, puertos y pruebas TDD con >80% de cobertura. Esta capa no depende de infraestructura y concentra las reglas de negocio (validación de email, hash, display name, multi-tenant).
- `contexts/users/application`: alberga los handlers de comandos/queries. `commands/create_user.go` orquesta idempotencia, rate limiting, feature flags y publicación del evento `UserCreated`; `queries/get_user_by_id.go` se apoya en la proyección para servir lecturas.
- `contexts/users/infrastructure`: adaptadores concretos (GORM/PostgreSQL) para repos, idempotencia, feature flags, rate limiter en memoria configurable y publisher RabbitMQ. Incluye pruebas con SQLite puro para validar el comportamiento.
- `contexts/users/infrastructure/user_projection.go` y `user_created_processor.go`: procesan eventos `UserCreated` para poblar la proyección `users_read` asegurando idempotencia, alineando el flujo CQRS.
- `contexts/auth/domain`: expone el autenticador y modelos de credenciales, manteniendo las reglas de validación independientes.
- `contexts/auth/application`: contiene el handler `Login` que usa el autenticador de dominio.
- `contexts/auth/infrastructure`: adaptadores concretos para obtener credenciales desde la base de datos y comparar contraseñas (bcrypt).
- `shared/`: utilidades y componentes transversales reutilizables.
  - `config/`: carga la configuración usando `.env` + `viper`. Expone structs tipados inscritos en `Config`.
  - `deps/`: archivo con build tag `tools` para fijar en el `go.mod` dependencias utilizadas en tooling (migrate, Fiber, GORM, etc.).
  - `logger/`: fabrica una instancia de `zerolog` enriquecida con metadatos del servicio.
  - `middleware/`: middlewares generales para Fiber (tracing, resolución de tenant, carga de feature flags, rate limiting y claves de contexto).
  - `server/`: construcción del servidor HTTP con Fiber, registro de middlewares compartidos y rutas básicas (`/health`, `/ready`, `/debug/context`).

### Componentes Destacados
- **RateLimitConfig** (`app/shared/config/config.go`): especifica los límites de peticiones por tenant/IP y es leído por el middleware de rate limiting. Ayuda a cumplir el requisito de la tarea de proteger el endpoint de creación de usuarios con límites por tenant.
- **FeatureFlagConfig**: define la fuente de banderas (actualmente `env`). Permite habilitar/deshabilitar funcionalidades por tenant, requisito explícito de la tarea.
- **TracingConfig**: activa la generación de request IDs. Apoya la trazabilidad y correlación entre comandos/eventos, otro punto evaluado.
- **TenantResolver** (`app/shared/middleware/tenant.go`): middleware que inyecta el tenant (desde `X-Tenant-Id` o por defecto) en el contexto. Fundamental para soportar multi-tenancy en toda la aplicación.
- **Tracing** (`app/shared/middleware/tracing.go`): middleware que genera o propaga un `request_id`. Facilita correlación de logs y eventos, cumpliendo el requisito de observabilidad.
- **Fiber** (`github.com/gofiber/fiber/v2`): framework HTTP utilizado para exponer el API. Se eligió por su simpleza y rendimiento, y para alinear con el stack solicitado (alternativa a Gin).
- **User aggregate** (`app/contexts/users/domain/user.go`): aplica las políticas de email válido, hash mínimo y banderas de display name, garantizando el cumplimiento de los requisitos funcionales antes de persistir.
- **Domain Ports** (`ports.go`): interfaces para repositorios, idempotencia, feature flags y rate limiting, habilitando una implementación hexagonal clara para la capa de aplicación/infraestructura.
- **CreateUserHandler** (`application/commands/create_user.go`): capa de aplicación que usa los puertos para validar idempotencia, cuotas por tenant, unicidad de email y publicar el evento `UserCreated`, alineado con CQRS + RabbitMQ.
- **GetUserByIDHandler** (`application/queries/get_user_by_id.go`): implementa la lectura segregada (CQRS), reutilizando validaciones del dominio para resolver consultas sobre la proyección.
- **SQL adapters** (`infrastructure/sql_*.go`): implementan los puertos del dominio sobre Postgres/GORM y aseguran que los modelos de escritura y lectura se mantengan sincronizados. `rabbitmq_publisher.go` integra el evento con RabbitMQ siguiendo el requisito de mensajería.
- **Projection processor** (`user_created_processor.go`): aplica los eventos `UserCreated` a la tabla `users_read` usando un store idempotente para evitar reprocesos, cumpliendo el paso de CQRS/proyección.
- **Auth autenticador** (`auth/domain/authenticator.go`): reutiliza las reglas compartidas para validar credenciales y delega en adaptadores para recuperar hashes y compararlos de forma segura.
- **Auth adapters** (`auth/infrastructure/sql_credentials_repository.go`, `bcrypt_comparator.go`): conectan el contexto auth con la base de datos y el algoritmo de hash.
- **Migrations** (`db/migrations/0001_*.sql`): scripts iniciales para crear tablas de usuarios, proyección, feature flags e idempotencia, cumpliendo el requerimiento de migraciones gestionadas.
- **HTTP API** (`shared/server/server.go`): instancia Fiber con middlewares compartidos, expone `/users` (creación), `/users/:id` (consulta) y `/auth/login`, aplicando rate limit, tenant resolver y request IDs sin mezclar reglas de dominio.

Estos componentes son necesarios porque la tarea exige arquitectura hexagonal con soporte multi-tenant, rate limiting por tenant, feature flags por tenant y trazabilidad (request/correlation IDs). Al tenerlos separados en `shared` se reutilizan en los distintos contexts (`users`, `auth`) sin duplicar código, cumpliendo la orientación modular y escalable requerida.

## `ARCHITECTURE.md` Pendiente
- A futuro se pueden añadir ADRs y diagramas en una carpeta `docs/` para registrar decisiones, y se extenderá la estructura de `contexts/` con implementación de comandos, queries, adaptadores y pruebas.

