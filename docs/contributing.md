## Guía de Contribución y Estándares

### Estilo de código
- Todo el código Go debe formatearse con `gofmt` (`make fmt`).
- Ejecuta `golangci-lint` antes de abrir un PR (`make lint`). No ignores advertencias sin justificarlo.
- Usa contextos (`context.Context`) en funciones públicas que llamen a servicios externos o base de datos.
- Evita lógica de negocio en handlers HTTP; delega en la capa de aplicación/domino.

### Logs y observabilidad
- Usa el logger compartido (`app/shared/logger`) y registra mensajes estructurados: `tenant_id`, `request_id`, `service`, `version`.
- Errores deben registrarse con `Err(err)` y mensajes concisos. Evita logs duplicados (un mismo error no se loguea en varias capas).
- Mantén los plazos en UTC (`time.Now().UTC()`), especialmente al crear eventos o timestamps almacenados.

### Pruebas
- Cubre el dominio con ≥80 % de cobertura. Usa fakes/mocks para puertos en la capa de aplicación.
- Para nuevas features, incluye pruebas que validen idempotencia y comportamiento multi-tenant.
- Ejecuta `make test-cover` y adjunta el resumen (`go tool cover -func=coverage.out`) en el PR.

### Commits y ramas
- Ramas: `feature/<descripcion-corta>` o `fix/<ticket>`.
- Mensajes de commit en español, formato: `Contexto: acción breve` (ej. `users: añade validación de feature flag`).
- Si el cambio altera arquitectura, referencia la ADR correspondiente o adjunta una nueva.

### Flujo antes de PR
1. `make fmt`
2. `make lint`
3. `go test ./... -coverpkg=./... -coverprofile=coverage.out`
4. `go tool cover -func=coverage.out`
5. Actualiza documentación o ADRs si aplica.

### Revisión de cambios
- Describe impacto, riesgos y pasos para probar.
- Señala qué tenants/feature flags se ven afectados.
- Si introduces configuraciones nuevas, documenta los valores por defecto en `README.md`.

