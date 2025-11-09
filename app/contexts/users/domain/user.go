package domain

import (
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// UserID representa el identificador único e inmutable de un usuario.
type UserID string

// TenantID representa al tenant dueño del usuario.
type TenantID string

// Email representa la dirección de correo validada.
type Email string

// PasswordHash representa un hash de contraseña ya generado.
type PasswordHash string

// User encapsula el estado y reglas de negocio del agregado usuario.
type User struct {
	id          UserID       // Identificador único.
	tenantID    TenantID     // Tenant propietario.
	name        string       // Nombre del usuario.
	email       Email        // Email del usuario.
	password    PasswordHash // Hash de la contraseña.
	displayName string       // Nombre público opcional.
	createdAt   time.Time    // Fecha de creación.
}

// Features provee flags que afectan el comportamiento del dominio.
type Features struct {
	DisplayNameEnabled bool // Indica si el tenant permite usar display name.
}

// emailRegex se usa para validar correos con un patrón simple.
var emailRegex = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// passwordHashMinLength define el mínimo razonable para considerar un hash (ej. bcrypt >= 60 chars).
const passwordHashMinLength = 60

// NewUser crea un nuevo usuario validando todas las reglas del dominio.
func NewUser(rawID string, rawTenant string, rawName string, rawEmail string, rawPasswordHash string, rawDisplayName string, features Features, now time.Time) (*User, error) {
	cleanID := strings.TrimSpace(rawID) // Normalizamos el identificador.
	userID, err := newUserID(cleanID)   // Validamos y convertimos el ID.
	if err != nil {
		return nil, err // Propagamos el error específico.
	}

	cleanTenant := strings.TrimSpace(rawTenant) // Normalizamos el tenant.
	tenantID, err := newTenantID(cleanTenant)   // Validamos y convertimos el tenant.
	if err != nil {
		return nil, err // Propagamos error de tenant.
	}

	name := strings.TrimSpace(rawName) // Limpiamos el nombre.
	if len(name) < 2 {                 // Exigimos al menos 2 caracteres.
		return nil, ErrInvalidName // El nombre es inválido.
	}

	emailCandidate := strings.TrimSpace(rawEmail) // Limpiamos el correo.
	if !emailRegex.MatchString(emailCandidate) {  // Validamos el patrón.
		return nil, ErrInvalidEmail // Email inválido.
	}
	email := Email(strings.ToLower(emailCandidate)) // Guardamos en minúsculas para consistencia.

	passwordHash := strings.TrimSpace(rawPasswordHash) // Limpiamos el hash.
	if len(passwordHash) < passwordHashMinLength {     // Validamos longitud mínima.
		return nil, ErrInvalidPasswordHash // Hash inválido.
	}

	displayName := strings.TrimSpace(rawDisplayName)       // Normalizamos display name.
	if displayName != "" && !features.DisplayNameEnabled { // Si viene valor y la bandera está apagada.
		return nil, ErrDisplayNameNotAllowed // No permitido por feature flag.
	}

	if now.IsZero() { // Rechazamos timestamps vacíos.
		now = time.Now().UTC() // Garantizamos valor consistente.
	}

	return &User{ // Construimos el agregado.
		id:          userID,
		tenantID:    tenantID,
		name:        name,
		email:       email,
		password:    PasswordHash(passwordHash),
		displayName: displayName,
		createdAt:   now.UTC(),
	}, nil
}

// ID devuelve el identificador único del usuario.
func (u *User) ID() UserID {
	return u.id
}

// TenantID devuelve el tenant asociado al usuario.
func (u *User) TenantID() TenantID {
	return u.tenantID
}

// Name devuelve el nombre almacenado.
func (u *User) Name() string {
	return u.name
}

// Email devuelve el email canonicalizado.
func (u *User) Email() Email {
	return u.email
}

// Password devuelve el hash de la contraseña.
func (u *User) Password() PasswordHash {
	return u.password
}

// DisplayName devuelve el nombre público (puede ser cadena vacía).
func (u *User) DisplayName() string {
	return u.displayName
}

// CreatedAt expone el timestamp de creación.
func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

// HasDisplayName indica si el usuario posee un display name válido.
func (u *User) HasDisplayName() bool {
	return u.displayName != ""
}

// String convierte el identificador a string.
func (id UserID) String() string {
	return string(id)
}

// String convierte el tenant a string.
func (id TenantID) String() string {
	return string(id)
}

// String convierte el email a string.
func (email Email) String() string {
	return string(email)
}

// String convierte el hash a string.
func (hash PasswordHash) String() string {
	return string(hash)
}

// ParseUserID es un helper para crear un UserID a partir de un string.
func ParseUserID(raw string) (UserID, error) {
	return newUserID(strings.TrimSpace(raw))
}

// ParseTenantID es un helper para crear un TenantID a partir de un string.
func ParseTenantID(raw string) (TenantID, error) {
	return newTenantID(strings.TrimSpace(raw))
}

// ParseEmail es un helper para normalizar un email en formato Email.
func ParseEmail(raw string) (Email, error) {
	candidate := strings.TrimSpace(raw)
	if !emailRegex.MatchString(candidate) {
		return "", ErrInvalidEmail
	}
	return Email(strings.ToLower(candidate)), nil
}

// newUserID valida y crea un UserID.
func newUserID(raw string) (UserID, error) {
	if raw == "" { // ID vacío no es válido.
		return "", ErrInvalidUserID
	}
	if _, err := uuid.Parse(raw); err != nil { // Validamos formato UUID.
		return "", ErrInvalidUserID
	}
	return UserID(raw), nil // Retornamos tipo fuerte.
}

// newTenantID valida y crea un TenantID.
func newTenantID(raw string) (TenantID, error) {
	if raw == "" { // Tenant vacío no se permite.
		return "", ErrInvalidTenantID
	}
	return TenantID(strings.ToLower(raw)), nil // Retornamos en minúsculas para consistencia.
}
