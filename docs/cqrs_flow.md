## Flujo CQRS de Creación de Usuario

### 1. Camino de comando (escritura)

```mermaid
sequenceDiagram
    autonumber
    participant Client
    participant HTTP as Fiber (/users)
    participant App as CreateUserHandler
    participant Domain as domain.User
    participant Repo as SQLUserRepository
    participant Flags as FeatureFlagProvider
    participant Idem as IdempotencyStore
    participant Rate as RateLimiter

    Client->>HTTP: POST /users<br/>X-Tenant-Id + Idempotency-Key
    HTTP->>App: CreateUserCommand
    App->>Idem: Store(tenant, idempotency)
    alt clave existente
        Idem-->>App: false
        App-->>HTTP: AlreadyHandled
        HTTP-->>Client: 200 already_processed
    else clave nueva
        Idem-->>App: true
        App->>Rate: Reserve(tenant, "create_user")
        Rate-->>App: ok
        App->>Flags: IsDisplayNameEnabled(tenant)
        Flags-->>App: bool
        App->>Repo: ExistsByEmail(tenant, email)
        Repo-->>App: bool
        App->>Domain: NewUser(..., features)
        Domain-->>App: User agregado
        App->>Repo: Save(User)
        Repo-->>App: ok
        App->>HTTP: CreateUserResult(User)
        HTTP-->>Client: 201 Created + user_id
    end
```

### 2. Publicación y proyección (lectura)

```mermaid
sequenceDiagram
    autonumber
    participant App as CreateUserHandler
    participant Publisher as UserEventPublisher
    participant Projector as UserProjectionUpdater
    participant DBWrite as users (tabla escritura)
    participant DBRead as users_read (proyección)

    App->>Publisher: PublishUserCreated(evento)
    Publisher->>Projector: Process(UserCreatedEvent)
    Projector->>DBWrite: Leer usuario persistido
    Projector->>DBRead: Upsert(users_read)
    Projector-->>Publisher: ok
    note over DBRead: Proyección lista para GET /users/:id
```

### 3. Lectura posterior (query)

```mermaid
sequenceDiagram
    autonumber
    participant Client
    participant HTTP as Fiber (/users/:id)
    participant Query as GetUserByIDHandler
    participant DBRead as users_read

    Client->>HTTP: GET /users/:id<br/>X-Tenant-Id
    HTTP->>Query: GetUserByIDQuery
    Query->>DBRead: SELECT ... FROM users_read
    DBRead-->>Query: Proyección del usuario
    Query-->>HTTP: UserReadModel
    HTTP-->>Client: 200 OK + payload
```

Cada diagrama resalta una etapa distinta del modelo CQRS: primero el comando que valida reglas e inserta en el modelo de escritura, luego la publicación que actualiza la proyección, y por último la lectura que responde a los clientes usando `users_read`.

