# ADR 0003: Feature Flags Persistidas en Base de Datos

## Contexto
- Necesitamos habilitar o deshabilitar funcionalidades (ej. `display_name`) por tenant sin desplegar nuevas versiones.
- La capa HTTP recibe peticiones concurrentes; las decisiones de feature deben ser consistentes y auditables.
- Algunas flags deben cambiarse desde operaciones o scripts administrativos, no desde el código.

## Decisión
- Persistimos las feature flags en una tabla `feature_flags` (clave primaria `(tenant_id, name)` y columna `enabled`).
- Implementamos un `FeatureFlagProvider` que consulta la tabla usando GORM (`SQLFeatureFlagProvider`).
- Si la bandera no existe, la tratamos como `false` por defecto.
- Permitimos un origen alternativo por entorno (`FEATURE_FLAG_SOURCE=env`) para escenarios simples, pero la ruta principal es la base de datos.

## Consecuencias
- Podemos habilitar features por tenant ejecutando un simple `INSERT ... ON CONFLICT DO UPDATE`.
- Mantener las flags en la base centraliza auditoría y permite integrarse con paneles de administración futuros.
- Añade una consulta extra en el flujo de creación de usuarios; mitigamos el costo con un índice sobre `(tenant_id, name)`.
- Requiere migraciones y sincronización cuando se despliegan nuevos tenants (crear filas iniciales si aplica).

