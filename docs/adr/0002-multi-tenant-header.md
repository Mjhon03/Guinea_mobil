# ADR 0002: Resolución de Tenant vía Header HTTP

## Contexto
- La aplicación debe servir a múltiples clientes (tenants) sobre la misma infraestructura.
- Se necesita aislar datos, aplicar límites y habilitar features diferentes según el tenant.
- Las peticiones pueden provenir de distintos canales (API pública, scripts internos, integraciones externas).

## Decisión
- Definimos el header `X-Tenant-Id` como requisito en todas las peticiones HTTP.
- Creamos un middleware (`app/shared/middleware/tenant.go`) que toma el valor del header, lo valida, y lo coloca en el contexto de Fiber.
- Si el header no se envía, usamos `config.App.DefaultTenant` como fallback controlado.
- Los repositorios filtran todas las operaciones por `tenant_id`, y los feature flags se resuelven con el mismo identificador.

## Consecuencias
- Los clientes deben incluir el header siempre; la documentación lo resalta y provee ejemplos.
- Facilita instrumentar rate limiting, feature flags y auditoría por tenant.
- Permite agregar nuevos tenants sin desplegar instancias separadas.
- Requiere pruebas adicionales para asegurar que la falta del header produce errores claros y no mezcla datos.

