package commands

import (
	"context"
	"time"

	authdomain "github.com/GuineaMobile/backend-init/app/contexts/auth/domain"
)

// LoginCommand representa un intento de autenticación.
type LoginCommand struct {
	TenantID string    // Tenant que realiza la petición.
	Email    string    // Email del usuario.
	Password string    // Contraseña en texto plano.
	IssuedAt time.Time // Momento en que se emitió el comando.
}

// LoginResult resume el resultado del login.
type LoginResult struct {
	UserID string   // Identificador del usuario autenticado.
	Roles  []string // Roles asociados (simplificado).
}

// LoginHandler usa el autenticador de dominio para verificar credenciales.
type LoginHandler struct {
	authenticator *authdomain.Authenticator // Servicio de dominio.
}

// NewLoginHandler construye el handler.
func NewLoginHandler(authenticator *authdomain.Authenticator) *LoginHandler {
	return &LoginHandler{authenticator: authenticator}
}

// Handle ejecuta el comando y retorna el resultado.
func (h *LoginHandler) Handle(ctx context.Context, cmd LoginCommand) (LoginResult, error) {
	if cmd.IssuedAt.IsZero() {
		cmd.IssuedAt = time.Now().UTC()
	}

	credentials, err := h.authenticator.Authenticate(ctx, cmd.TenantID, cmd.Email, cmd.Password)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		UserID: credentials.UserID,
		Roles:  credentials.Roles,
	}, nil
}
