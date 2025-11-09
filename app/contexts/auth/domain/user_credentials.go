package domain

import "time"

// UserCredentials representa la información necesaria para autenticar a un usuario.
type UserCredentials struct {
	UserID    string    // Identificador del usuario.
	TenantID  string    // Tenant al que pertenece.
	Email     Email     // Email validado.
	Hash      string    // Hash de la contraseña.
	Roles     []string  // Roles asociados.
	CreatedAt time.Time // Fecha de creación del registro.
}
