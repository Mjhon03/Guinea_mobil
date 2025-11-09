package commands

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
)

// UserEventPublisher abstrae la publicación de eventos hacia el bus (RabbitMQ u otro adaptador).
type UserEventPublisher interface {
	PublishUserCreated(ctx context.Context, event domain.UserCreatedEvent) error // Emite el evento cuando un usuario es creado.
}

// CreateUserCommand representa los datos necesarios para crear un usuario.
type CreateUserCommand struct {
	RequestID      string    // Correlation ID para trazabilidad.
	IdempotencyKey string    // Clave idempotente que evita duplicados.
	TenantID       string    // Tenant de la operación.
	UserID         string    // Identificador del usuario.
	Name           string    // Nombre del usuario.
	Email          string    // Email del usuario.
	PasswordHash   string    // Hash de la contraseña.
	DisplayName    string    // Display name opcional.
	IssuedAt       time.Time // Momento en que se emitió el comando.
}

// CreateUserResult describe el resultado del handler.
type CreateUserResult struct {
	User           *domain.User // Usuario recién creado.
	AlreadyHandled bool         // true si el comando ya había sido procesado (idempotencia).
}

// CreateUserHandler orquesta la creación de usuarios aplicando reglas de dominio y puertos.
type CreateUserHandler struct {
	repo        domain.UserRepository      // Repositorio de dominio para persistir usuarios.
	idempotency domain.IdempotencyStore    // Almacén para claves idempotentes.
	rateLimiter domain.RateLimiterPort     // Control de cuotas por tenant.
	flags       domain.FeatureFlagProvider // Fuente de feature flags por tenant.
	publisher   UserEventPublisher         // Canal de publicación de eventos.
}

// ErrMissingIdempotencyKey se devuelve cuando el comando no incluye una clave idempotente.
var ErrMissingIdempotencyKey = errors.New("users.application: missing idempotency key")

// NewCreateUserHandler construye el handler con sus dependencias.
func NewCreateUserHandler(repo domain.UserRepository, idempotency domain.IdempotencyStore, rateLimiter domain.RateLimiterPort, flags domain.FeatureFlagProvider, publisher UserEventPublisher) *CreateUserHandler {
	return &CreateUserHandler{ // Retornamos la estructura preparada.
		repo:        repo,
		idempotency: idempotency,
		rateLimiter: rateLimiter,
		flags:       flags,
		publisher:   publisher,
	}
}

// Handle ejecuta la lógica del comando respetando idempotencia y reglas del dominio.
func (h *CreateUserHandler) Handle(ctx context.Context, cmd CreateUserCommand) (CreateUserResult, error) {
	if strings.TrimSpace(cmd.IdempotencyKey) == "" { // Rechazamos comandos sin clave idempotente.
		return CreateUserResult{}, ErrMissingIdempotencyKey
	}

	tenantID, err := domain.ParseTenantID(cmd.TenantID) // Normalizamos y validamos tenant.
	if err != nil {
		return CreateUserResult{}, err
	}

	userID, err := domain.ParseUserID(cmd.UserID) // Normalizamos y validamos el ID de usuario.
	if err != nil {
		return CreateUserResult{}, err
	}

	created, err := h.idempotency.Store(ctx, tenantID, cmd.IdempotencyKey) // Intentamos registrar la clave idempotente.
	if err != nil {
		return CreateUserResult{}, err // Propagamos errores del almacén.
	}
	if !created { // Si ya existía, el comando fue procesado antes.
		return CreateUserResult{AlreadyHandled: true}, nil
	}

	if err := h.rateLimiter.Reserve(ctx, tenantID, "create_user"); err != nil { // Reservamos quota para la acción.
		return CreateUserResult{}, err
	}

	displayEnabled, err := h.flags.IsDisplayNameEnabled(ctx, tenantID) // Consultamos las feature flags para el tenant.
	if err != nil {
		return CreateUserResult{}, err
	}

	email, err := domain.ParseEmail(cmd.Email) // Normalizamos y validamos email antes de consultar.
	if err != nil {
		return CreateUserResult{}, err
	}

	emailUsed, err := h.repo.ExistsByEmail(ctx, tenantID, email) // Verificamos unicidad del email.
	if err != nil {
		return CreateUserResult{}, err
	}
	if emailUsed { // Si ya existe, retornamos el error de dominio.
		return CreateUserResult{}, domain.ErrEmailAlreadyUsed
	}

	user, err := domain.NewUser(userID.String(), tenantID.String(), cmd.Name, email.String(), cmd.PasswordHash, cmd.DisplayName, domain.Features{DisplayNameEnabled: displayEnabled}, cmd.IssuedAt) // Construimos el agregado usuario.
	if err != nil {
		return CreateUserResult{}, err
	}

	if err := h.repo.Save(ctx, user); err != nil { // Persistimos el usuario en el repositorio de dominio.
		return CreateUserResult{}, err
	}

	event := domain.NewUserCreatedEvent(user, cmd.RequestID, cmd.IssuedAt) // Creamos el evento de dominio.
	if err := h.publisher.PublishUserCreated(ctx, event); err != nil {     // Lo enviamos al bus.
		return CreateUserResult{}, err
	}

	return CreateUserResult{User: user}, nil // Retornamos el resultado exitoso.
}
