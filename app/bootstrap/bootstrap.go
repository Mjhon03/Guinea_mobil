package bootstrap

import (
	"context" // Contextos para shutdown ordenado.
	"time"    // Manejo de timeouts y timestamps.

	authcommands "github.com/GuineaMobile/backend-init/app/contexts/auth/application/commands"   // Handler de login.
	authdomain "github.com/GuineaMobile/backend-init/app/contexts/auth/domain"                   // Autenticador de dominio.
	authinfra "github.com/GuineaMobile/backend-init/app/contexts/auth/infrastructure"            // Adaptadores de auth.
	userscommands "github.com/GuineaMobile/backend-init/app/contexts/users/application/commands" // Handler create user.
	usersqueries "github.com/GuineaMobile/backend-init/app/contexts/users/application/queries"   // Handler get user.
	usersinfra "github.com/GuineaMobile/backend-init/app/contexts/users/infrastructure"          // Adaptadores de users.
	"github.com/GuineaMobile/backend-init/app/shared/config"                                     // Carga de configuración.
	"github.com/GuineaMobile/backend-init/app/shared/logger"                                     // Logger basado en zerolog.
	"github.com/GuineaMobile/backend-init/app/shared/server"                                     // Servidor HTTP Fiber.
	"github.com/rs/zerolog"                                                                      // Tipo del logger.
	"gorm.io/driver/postgres"                                                                    // Driver GORM para Postgres.
	"gorm.io/gorm"                                                                               // ORM utilizado.
)

// Application representa el contenedor de dependencias de alto nivel.
type Application struct {
	Config *config.Config // Configuración cargada desde .env/entorno.
	Log    zerolog.Logger // Logger con metadatos de la app.
	Server *server.Server // Servidor HTTP listo para arrancar.
	DB     *gorm.DB       // Conexión GORM para su eventual cierre.
}

// Initialize carga la configuración, crea el logger, inicializa las dependencias y devuelve la aplicación.
func Initialize() (*Application, error) {
	cfg := config.MustLoad()               // Cargamos configuración (.env + env vars).
	log := logger.New(cfg)                 // Instanciamos logger global.
	log.Info().Msg("configuration loaded") // Dejamos registro de arranque.

	db, err := gorm.Open(postgres.Open(cfg.Database.URL), &gorm.Config{}) // Abrimos conexión a Postgres vía GORM.
	if err != nil {
		return nil, err // Propagamos error si la conexión falla.
	}

	if err := usersinfra.AutoMigrate(db); err != nil { // Ejecutamos migraciones automáticas del contexto users.
		return nil, err
	}

	userRepo := usersinfra.NewSQLUserRepository(db)                                                              // Repositorio de escritura usuarios.
	userReadRepo := usersinfra.NewSQLUserReadRepository(db)                                                      // Repositorio de lectura usuarios.
	idempotencyStore := usersinfra.NewSQLIdempotencyStore(db)                                                    // Store de claves idempotentes.
	flagProvider := usersinfra.NewSQLFeatureFlagProvider(db)                                                     // Proveedor de feature flags.
	rateLimiter := usersinfra.NewInMemoryTenantRateLimiter(cfg.RateLimit.RequestsPerMinute, cfg.RateLimit.Burst) // Rate limiter por tenant.
	projectionUpdater := usersinfra.NewUserProjectionUpdater(db)                                                 // Updater que mantiene la proyección.
	eventPublisher := usersinfra.NewImmediateUserPublisher(projectionUpdater, log)                               // Publisher sincrónico que actualiza proyección y registra eventos.

	createUserHandler := userscommands.NewCreateUserHandler(userRepo, idempotencyStore, rateLimiter, flagProvider, eventPublisher) // Handler de creación de usuarios.
	getUserHandler := usersqueries.NewGetUserByIDHandler(userReadRepo)                                                             // Handler de consulta de usuarios.

	credentialRepo := authinfra.NewSQLCredentialRepository(db)               // Repositorio de credenciales.
	comparator := authinfra.NewBcryptComparator()                            // Comparador bcrypt.
	authenticator := authdomain.NewAuthenticator(credentialRepo, comparator) // Autenticador de dominio.
	loginHandler := authcommands.NewLoginHandler(authenticator)              // Handler de login.

	srv := server.New(cfg, log, createUserHandler, getUserHandler, loginHandler) // Construimos el servidor HTTP con los handlers listos.

	return &Application{ // Retornamos la aplicación con todas las dependencias.
		Config: cfg,
		Log:    log,
		Server: srv,
		DB:     db,
	}, nil
}

// Start arranca el servidor Fiber escuchando en la dirección configurada.
func (a *Application) Start() error {
	addr := a.Server.Addr()                                      // Obtenemos host:port desde la config.
	a.Log.Info().Str("addr", addr).Msg("fiber server listening") // Registramos el bind.
	return a.Server.Fiber.Listen(addr)                           // Iniciamos el servidor.
}

// Shutdown realiza un apagado ordenado del servidor HTTP y cierra la conexión a la base de datos.
func (a *Application) Shutdown(ctx context.Context) error {
	deadline, cancel := context.WithTimeout(ctx, 5*time.Second) // Definimos timeout para el shutdown.
	defer cancel()                                              // Aseguramos liberar el contexto.

	a.Log.Info().Msg("shutting down HTTP server")                        // Registramos el inicio del shutdown.
	if err := a.Server.Fiber.ShutdownWithContext(deadline); err != nil { // Cerramos el servidor HTTP.
		return err
	}

	sqlDB, err := a.DB.DB() // Obtenemos *sql.DB subyacente.
	if err != nil {
		return err
	}
	return sqlDB.Close() // Cerramos la conexión a la base de datos.
}
