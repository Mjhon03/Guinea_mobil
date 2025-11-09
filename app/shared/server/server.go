package server

import (
	"context"  // Contexto para propagar cancelaciones.
	"errors"   // Manejo de errores puntuales.
	"fmt"      // Formateo de cadenas para Addr.
	"net/http" // Constantes de estado HTTP.
	"time"     // Tiempos y timestamps.

	authcommands "github.com/GuineaMobile/backend-init/app/contexts/auth/application/commands"   // Handler de login.
	authdomain "github.com/GuineaMobile/backend-init/app/contexts/auth/domain"                   // Errores de dominio auth.
	userscommands "github.com/GuineaMobile/backend-init/app/contexts/users/application/commands" // Handler de creación de usuario.
	usersqueries "github.com/GuineaMobile/backend-init/app/contexts/users/application/queries"   // Handler de consulta usuario.
	usersdomain "github.com/GuineaMobile/backend-init/app/contexts/users/domain"                 // Errores de dominio usuario.
	"github.com/GuineaMobile/backend-init/app/shared/config"                                     // Configuración global.
	"github.com/GuineaMobile/backend-init/app/shared/middleware"                                 // Middlewares compartidos.
	"github.com/gofiber/fiber/v2"                                                                // Servidor HTTP principal.
	"github.com/gofiber/fiber/v2/middleware/recover"                                             // Middleware de recuperación de panics.
	"github.com/google/uuid"                                                                     // Generación de identificadores.
	"github.com/rs/zerolog"                                                                      // Logger estructurado.
	"golang.org/x/crypto/bcrypt"                                                                 // Generación de hashes de contraseña.
)

// Server agrupa Fiber con la configuración, logger y handlers de negocio.
type Server struct {
	Fiber             *fiber.App                       // Instancia de Fiber expuesta.
	Config            *config.Config                   // Configuración leída desde .env.
	Log               zerolog.Logger                   // Logger usado en el API.
	createUserHandler *userscommands.CreateUserHandler // Handler para crear usuarios.
	getUserHandler    *usersqueries.GetUserByIDHandler // Handler para consultas por ID.
	loginHandler      *authcommands.LoginHandler       // Handler para autenticación.
}

// New construye el servidor HTTP con todos los middlewares y rutas necesarias.
func New(cfg *config.Config, log zerolog.Logger, createUserHandler *userscommands.CreateUserHandler, getUserHandler *usersqueries.GetUserByIDHandler, loginHandler *authcommands.LoginHandler) *Server {
	app := fiber.New(fiber.Config{ // Inicializamos Fiber.
		AppName: cfg.App.Name, // Configuramos el nombre de la app para métricas/logs.
	})

	app.Use(recover.New())   // Evitamos que un panic tumbe el proceso.
	if cfg.Tracing.Enabled { // Solo activamos tracing si está habilitado.
		app.Use(middleware.Tracing()) // Generamos/propagamos request IDs.
	}
	app.Use(middleware.TenantResolver(cfg))    // Resolvemos el tenant según el header.
	app.Use(middleware.FeatureFlagLoader(cfg)) // Cargamos flags por tenant.
	app.Use(middleware.RateLimiter(cfg))       // Aplicamos rate limit global configurado.
	app.Use(middleware.RequestMetrics())       // Instrumentamos métricas de peticiones.
	app.Use(middleware.RequestLogger(log))     // Registramos logs estructurados por petición.

	registerDefaultRoutes(app)                                      // Exponemos health/ready/debug.
	registerUserRoutes(app, createUserHandler, getUserHandler, log) // Registramos rutas del contexto users.
	registerAuthRoutes(app, loginHandler)                           // Registramos rutas del contexto auth.

	return &Server{ // Devolvemos la estructura preparada para usarse.
		Fiber:             app,
		Config:            cfg,
		Log:               log,
		createUserHandler: createUserHandler,
		getUserHandler:    getUserHandler,
		loginHandler:      loginHandler,
	}
}

// Addr arma host:port para levantar el servidor.
func (s *Server) Addr() string {
	return fmt.Sprintf("%s:%d", s.Config.HTTP.Host, s.Config.HTTP.Port) // Construimos host:port a partir de la config.
}

// registerDefaultRoutes define endpoints de salud y debug.
func registerDefaultRoutes(app *fiber.App) {
	app.Get("/health", func(c *fiber.Ctx) error { // Health check básico.
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/ready", func(c *fiber.Ctx) error { // Ready check para orquestadores.
		return c.JSON(fiber.Map{"status": "ready"})
	})
	app.Get("/debug/context", func(c *fiber.Ctx) error { // Exponemos datos internos útiles.
		return c.JSON(fiber.Map{
			"tenant_id":     c.Locals(middleware.TenantIDKey),
			"request_id":    c.Locals(middleware.RequestIDKey),
			"feature_flags": c.Locals(middleware.FeatureFlagsKey),
		})
	})
	app.Get("/metrics", middleware.MetricsHandler()) // Exponemos métricas Prometheus.
}

// registerUserRoutes implementa POST /users y GET /users/:id.
func registerUserRoutes(app *fiber.App, createHandler *userscommands.CreateUserHandler, queryHandler *usersqueries.GetUserByIDHandler, log zerolog.Logger) {
	app.Post("/users", func(c *fiber.Ctx) error { // Endpoint de creación.
		var req struct { // Estructura inline para parsear JSON.
			Name        string `json:"name"`
			Email       string `json:"email"`
			Password    string `json:"password"`
			DisplayName string `json:"display_name"`
		}
		if err := c.BodyParser(&req); err != nil { // Validamos el cuerpo.
			return fiber.NewError(fiber.StatusBadRequest, "invalid body")
		}

		tenant, _ := c.Locals(middleware.TenantIDKey).(string) // Obtenemos el tenant.
		if tenant == "" {
			return fiber.NewError(fiber.StatusBadRequest, "missing tenant")
		}

		idempotency := c.Get("Idempotency-Key") // Leemos la clave idempotente del header.
		if idempotency == "" {
			return fiber.NewError(fiber.StatusBadRequest, "missing idempotency key")
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost) // Generamos hash para la contraseña.
		if err != nil {
			log.Error().Err(err).Msg("password hashing failed") // Registramos el error.
			return fiber.NewError(fiber.StatusInternalServerError, "password hashing failed")
		}

		requestID, _ := c.Locals(middleware.RequestIDKey).(string) // Recuperamos request id para trazabilidad.
		command := userscommands.CreateUserCommand{                // Construimos el comando para la capa de aplicación.
			RequestID:      requestID,
			IdempotencyKey: idempotency,
			TenantID:       tenant,
			UserID:         uuid.NewString(),
			Name:           req.Name,
			Email:          req.Email,
			PasswordHash:   string(hash),
			DisplayName:    req.DisplayName,
			IssuedAt:       time.Now().UTC(),
		}

		ctx := c.UserContext() // Contexto estándar para soportar cancelaciones.
		if ctx == nil {
			ctx = context.Background()
		}

		result, err := createHandler.Handle(ctx, command) // Ejecutamos el use case.
		if err != nil {
			return mapUserError(err) // Convertimos a respuesta HTTP.
		}

		if result.AlreadyHandled { // Si ya se había procesado, retornamos 200 con detalle.
			return c.Status(http.StatusOK).JSON(fiber.Map{
				"status":  "already_processed",
				"user_id": result.User.ID().String(),
			})
		}

		return c.Status(http.StatusCreated).JSON(fiber.Map{ // Usuario creado exitosamente.
			"user_id": result.User.ID().String(),
		})
	})

	app.Get("/users/:id", func(c *fiber.Ctx) error { // Endpoint de consulta por ID.
		tenant, _ := c.Locals(middleware.TenantIDKey).(string) // Tenant resuelto por middleware.
		if tenant == "" {
			return fiber.NewError(fiber.StatusBadRequest, "missing tenant")
		}

		query := usersqueries.GetUserByIDQuery{ // Construimos la consulta de aplicación.
			TenantID: tenant,
			UserID:   c.Params("id"),
		}

		ctx := c.UserContext() // Contexto de la petición actual.
		if ctx == nil {
			ctx = context.Background()
		}

		user, err := queryHandler.Handle(ctx, query) // Ejecutamos la consulta.
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if user == nil { // Usuario inexistente.
			return fiber.NewError(fiber.StatusNotFound, "user not found")
		}

		return c.JSON(fiber.Map{ // Serializamos la proyección de lectura.
			"id":           user.ID,
			"tenant_id":    user.TenantID,
			"name":         user.Name,
			"email":        user.Email,
			"display_name": user.DisplayName,
		})
	})
}

// registerAuthRoutes expone el endpoint de autenticación básica.
func registerAuthRoutes(app *fiber.App, loginHandler *authcommands.LoginHandler) {
	app.Post("/auth/login", func(c *fiber.Ctx) error { // Endpoint de login.
		var req struct { // Payload esperado.
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&req); err != nil { // Validamos JSON.
			return fiber.NewError(fiber.StatusBadRequest, "invalid body")
		}

		tenant, _ := c.Locals(middleware.TenantIDKey).(string) // Tenant resuelto.
		if tenant == "" {
			return fiber.NewError(fiber.StatusBadRequest, "missing tenant")
		}

		ctx := c.UserContext() // Contexto de ejecución.
		if ctx == nil {
			ctx = context.Background()
		}

		result, err := loginHandler.Handle(ctx, authcommands.LoginCommand{ // Ejecutamos login.
			TenantID: tenant,
			Email:    req.Email,
			Password: req.Password,
			IssuedAt: time.Now().UTC(),
		})
		if err != nil {
			return mapAuthError(err) // Convertimos el error del dominio auth.
		}

		return c.JSON(fiber.Map{ // Respondemos con información básica (mock token).
			"user_id": result.UserID,
			"roles":   result.Roles,
		})
	})
}

// mapUserError convierte errores del use case de usuarios.
func mapUserError(err error) error {
	switch {
	case errors.Is(err, usersdomain.ErrEmailAlreadyUsed): // Conflicto por email duplicado.
		return fiber.NewError(fiber.StatusConflict, err.Error())
	default: // Cualquier otro error se trata como interno.
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
}

// mapAuthError convierte errores del dominio auth a respuestas HTTP.
func mapAuthError(err error) error {
	switch {
	case errors.Is(err, authdomain.ErrInvalidCredentials), errors.Is(err, authdomain.ErrValidation): // Credenciales inválidas.
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	default: // Resto de errores como internos.
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
}
