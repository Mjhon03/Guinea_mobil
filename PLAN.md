# Plan de Trabajo para el Proyecto Backend (Hexagonal + CQRS)

## 1. Preparación Inicial
- [x] Configurar `go.mod`, módulos y dependencias básicas (Fiber, GORM, testify, zerolog, viper, golang-migrate, streadway/amqp).
- [x] Crear estructura de configuración (`/app/shared/config`) y cargar variables desde `.env`.
- [x] Definir Makefile y scripts básicos (`make up`, `make test`, `make migrate`).

## 2. Arquitectura Base
- [x] Definir componentes compartidos en `/app/shared` (config, logger, middlewares base).
- [x] Crear bootstrap de aplicación (`/app/bootstrap`) que inyecta configuración, logger y servidor HTTP.
- [x] Implementar servidor Fiber con middlewares (tracing, tenant resolver, rate limiting helper, feature flag loader) y rutas de health/ready.

## 3. Dominio Users (TDD)
- [x] Modelar entidad `User`, value objects (`UserID`, `Email`, `PasswordHash`, `TenantID`), reglas y políticas (email válido, password policy).
- [x] Definir puertos del dominio (`UserRepository`, `IdempotencyStore`, `FeatureFlagProvider`, `RateLimiter`).
- [x] Escribir pruebas unitarias (>80% coverage) para entidad y servicios de dominio.

## 4. Application Layer Users
- [x] Implementar comando `CreateUserCommand` + handler aplicando TDD.
- [x] Gestionar idempotency key y correlation/request id.
- [x] Publicar evento de dominio (p. ej., `UserCreated`) a través de RabbitMQ (interfaz de aplicación).
- [x] Implementar query `GetUserByIDQuery` + handler sobre el read model.
- [x] Tests unitarios con fakes/mocks para command y query.

## 5. Infraestructura Users
- [x] Adaptador de persistencia (PostgreSQL) para modelo de escritura: migraciones, repositorio y transacciones (implementado con GORM + migraciones SQL).
- [x] Adaptador de lectura (proyección/postgres específico) y repositorio de consultas.
- [x] Adaptador RabbitMQ: publisher para eventos `UserCreated` (pendiente wiring del consumer).
- [x] Configurar migraciones automáticas al arrancar (migraciones SQL generadas, helpers listos para bootstrap) y health/ready existentes.
- [x] Implementar rate limiting por tenant y feature flags (proveedores concretos + in-memory rate limiter configurable).

## 6. CQRS/Proyección Users
- [x] Consumidor/processor que recibe `UserCreatedEvent` y actualiza la proyección (`UserProjectionUpdater` + `UserCreatedEventProcessor`).
- [x] Asegurar idempotencia en consumidor y seguimiento con correlation id (store idempotente reutilizado).
- [x] Implementar pruebas de integración básicas (procesar evento JSON y verificar proyección).

## 7. Contexto Auth (MVP)
- [x] Definir entidades y servicios mínimos (autenticador con validación de credenciales).
- [x] Reutilizar componentes compartidos desde `/shared` (config, logger, middlewares).
- [x] Preparar comando inicial (`LoginCommand`) y adaptadores (repositorio + comparador bcrypt).

## 8. API HTTP y Entradas Externas
- [x] Definir rutas en el servidor (`/users`, `/users/:id`, `/auth/login`) reutilizando Fiber.
- [x] Registrar endpoints para comandos (POST `/users`) y queries (GET `/users/:id`), además de login básico (POST `/auth/login`).
- [x] Integrar middlewares multi-tenant, rate limit y feature flags en los endpoints registrados.
- [x] Exponer endpoints `/health` y `/ready` junto a `/debug/context` para trazabilidad.

## 9. Observabilidad y Logs
- [x] Configurar logger estructurado (zap/zerolog) con salida JSON.
- [x] Añadir métricas/tracing básicos (correlation id, tenant id).
- [x] Preparar configuración para environments (dev/prod) en `config` solo con cambiar las variables de entorno.

## 10. Docker & Dev Environment
- [x] Escribir `Dockerfile` multi-stage (build + runtime) para la app.
- [x] Definir `docker-compose.yml` con servicios: app, PostgreSQL, RabbitMQ (opcional Redis/Jaeger según necesidad).
- [x] Crear `.env.sample` y scripts de arranque (make up, make down, make logs).

## 11. Pruebas & Calidad
- [x] Asegurar cobertura ≥ 80% en dominio (`go test ./... -cover`).
- [x] Revisar/Añadir pruebas de idempotencia (mismo comando ⇒ un sólo usuario).
- [x] Ejecutar linters (golangci-lint) y revisar resultados.

## 12. Documentación
- [ ] Actualizar README con instrucciones de instalación, ejecución, migraciones y pruebas.
- [ ] Escribir 2-3 ADRs cortos en `/docs` (decisiones: Go + Hexagonal, CQRS con Rabbit, estrategia multi-tenant).
- [ ] Añadir diagrama Mermaid (comando → evento → proyección → query) en `/docs`.
- [ ] Documentar estándares de código, estructura de logs y guías de contribución.

## 13. Revisión Final
- [ ] Verificar Makefile y scripts (DX).
- [ ] Revisar composición de dependencias e inyección.
- [ ] Ejecutar pipeline local (tests, lint, build, docker compose up) y validar.
- [ ] Preparar resumen de trabajo y siguientes pasos.

