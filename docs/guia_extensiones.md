# Guía para Extender el Proyecto

## Antes de empezar
1. Define el nuevo problema que quieres resolver (ej. gestionar “equipos”, “planes” o “pagos”).
2. Escribe las reglas que no se pueden romper (qué datos son obligatorios, qué acciones deben ser únicas, etc.).
3. Crea historias o escenarios que luego convertirás en pruebas: piensa primero en comportamientos, no en tablas ni endpoints.

## Paso a paso para una nueva entidad
1. **Dominio**
   - Crea un paquete dentro de `app/contexts/<tu-contexto>/domain`.
   - Define las estructuras y reglas como hicimos con `User`.
   - Escribe pruebas unitarias que cubran casos felices, errores y ramas poco comunes.
2. **Aplicación**
   - Agrega comandos (para órdenes de cambio) y queries (para lecturas) en `application/commands` y `application/queries`.
   - Usa interfaces para depender del dominio, no de la infraestructura concreta.
   - Refuerza idempotencia, control de ritmo y banderas de funcionalidad si aplica.
3. **Infraestructura**
   - Implementa los puertos del dominio: repositorios, proveedores externos, publicadores de eventos.
   - Añade migraciones SQL en `db/migrations` si necesitas nuevas tablas o vistas.
   - Si usas RabbitMQ u otros servicios, registra colas o intercambios adicionales respetando los prefijos existentes.
4. **Interfaces (HTTP, colas, etc.)**
   - Declara los nuevos endpoints en `app/shared/server` siguiendo el patrón de rutas actuales.
   - Encapsula cualquier transformación o validación adicional en helpers, no dentro del handler.
   - Reutiliza middlewares de tenant, trazas y límites para garantizar consistencia.

## Validaciones adicionales
1. Refuerza las funciones del dominio cuando la lógica sea compartida por varios casos de uso.
2. Para validaciones específicas de entrada HTTP (ej. formato de JSON), agrégalas en el handler antes de construir comandos.
3. Si la validación depende de datos externos (consultas a la base), delega en los repositorios o servicios correspondientes.

## Checklist antes de abrir PR
- [ ] Pruebas unitarias y de aplicación cubren los nuevos escenarios.
- [ ] Cobertura del dominio nuevo se mantiene ≥ 80%.
- [ ] Migraciones se ejecutan correctamente (`make migrate-up` en local o `docker compose up --build`).
- [ ] La documentación o diagramas relevantes se actualizaron si aplica.
- [ ] Se ejecutó `golangci-lint run ./...` y no quedan observaciones pendientes.

## Sugerencia de estructura para un nuevo contexto
```
app/
  contexts/
    teams/
      domain/
        team.go
        team_test.go
        errors.go
        ports.go
      application/
        commands/
          create_team.go
          create_team_test.go
        queries/
          get_team_by_id.go
          get_team_by_id_test.go
      infrastructure/
        sql_repository.go
        sql_repository_test.go
        migrations.go
```
Adapta los nombres a tu caso de uso, conserva la organización por capas y favorece pruebas primero.

