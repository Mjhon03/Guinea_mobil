# ADR 0001: Arquitectura Hexagonal con CQRS

## Contexto
- Necesitamos un backend escalable que permita aislar lógica de negocio del transporte HTTP y de los adaptadores de infraestructura.
- Se requiere soportar operaciones de escritura y lectura con necesidades distintas (comandos vs. queries) e incorporar mensajería para eventos de dominio.
- El dominio debe ser testeable con alta cobertura sin depender de base de datos ni frameworks externos.

## Decisión
- Adoptamos arquitectura Hexagonal (Ports & Adapters) con tres capas claras: dominio, aplicación e infraestructura.
- Implementamos CQRS: comandos (`POST /users`) escriben en el modelo de dominio y publican eventos; queries (`GET /users/:id`) leen desde una proyección optimizada.
- Los adaptadores concretos (Postgres, RabbitMQ, HTTP Fiber) se inyectan vía interfaces definidas en el dominio.

## Consecuencias
- Mayor número de paquetes y archivos, pero se obtiene separación de responsabilidades clara.
- Las pruebas de dominio y aplicación se ejecutan en memoria usando fakes/mocks, lo que facilita TDD.
- Agregar nuevos canales (ej. CLI, gRPC) implica crear adaptadores sin reescribir reglas de negocio.
- El costo inicial de diseño es más alto, pero habilita escalar la solución (nuevas proyecciones, colas, integraciones) sin refactorizaciones masivas.

