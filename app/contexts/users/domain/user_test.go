package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// helperTime se usa para proporcionar un timestamp fijo en los tests.
var helperTime = time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)

// TestNewUserSuccess asegura que el constructor acepta parámetros válidos.
func TestNewUserSuccess(t *testing.T) {
	t.Parallel()                                                                                                                                            // Ejecutamos en paralelo para acelerar la suite.
	id := uuid.NewString()                                                                                                                                  // Generamos un UUID válido.
	user, err := NewUser(id, "Tenant-A", "John Doe", "john@example.com", strings.Repeat("a", 60), "Johnny", Features{DisplayNameEnabled: true}, helperTime) // Construimos el usuario con parámetros correctos.
	require.NoError(t, err)                                                                                                                                 // Esperamos ausencia de error.
	require.NotNil(t, user)                                                                                                                                 // Validamos que el usuario existe.
	require.Equal(t, id, user.ID().String())                                                                                                                // El ID debe coincidir.
	require.Equal(t, "tenant-a", user.TenantID().String())                                                                                                  // El tenant se normaliza a minúsculas.
	require.Equal(t, "john doe", strings.ToLower(user.Name()))                                                                                              // El nombre se conserva.
	require.Equal(t, "john@example.com", user.Email().String())                                                                                             // Email canonicalizado.
	require.Equal(t, strings.Repeat("a", 60), user.Password().String())                                                                                     // Hash almacenado.
	require.True(t, user.HasDisplayName())                                                                                                                  // Display name presente.
	require.Equal(t, helperTime, user.CreatedAt())                                                                                                          // Timestamp preservado.
}

// TestNewUserInvalidEmail verifica el rechazo de correos inválidos.
func TestNewUserInvalidEmail(t *testing.T) {
	t.Parallel()                                                                                                                                           // Paralelizamos el test.
	_, err := NewUser(uuid.NewString(), "tenant", "Name", "correo-no-valido", strings.Repeat("a", 60), "", Features{DisplayNameEnabled: true}, helperTime) // Intentamos crear usuario con correo inválido.
	require.ErrorIs(t, err, ErrInvalidEmail)                                                                                                               // Debe devolver ErrInvalidEmail.
}

// TestNewUserInvalidPasswordHash garantiza que hashes muy cortos se rechazan.
func TestNewUserInvalidPasswordHash(t *testing.T) {
	t.Parallel()                                                                                                                           // Paralelizamos el test.
	_, err := NewUser(uuid.NewString(), "tenant", "Name", "john@example.com", "short", "", Features{DisplayNameEnabled: true}, helperTime) // Hash demasiado corto.
	require.ErrorIs(t, err, ErrInvalidPasswordHash)                                                                                        // Esperamos error específico.
}

// TestNewUserDisplayNameNotAllowed prueba la validación de la feature flag.
func TestNewUserDisplayNameNotAllowed(t *testing.T) {
	t.Parallel()                                                                                                                                                  // Paralelizamos el test.
	_, err := NewUser(uuid.NewString(), "tenant", "Name", "john@example.com", strings.Repeat("a", 60), "Johnny", Features{DisplayNameEnabled: false}, helperTime) // Intentamos setear display name sin bandera.
	require.ErrorIs(t, err, ErrDisplayNameNotAllowed)                                                                                                             // Debe fallar con ErrDisplayNameNotAllowed.
}

// TestNewUserInvalidName asegura que nombres cortos no son aceptados.
func TestNewUserInvalidName(t *testing.T) {
	t.Parallel()                                                                                                                                        // Paralelizamos el test.
	_, err := NewUser(uuid.NewString(), "tenant", "A", "john@example.com", strings.Repeat("a", 60), "", Features{DisplayNameEnabled: true}, helperTime) // Nombre de un solo carácter.
	require.ErrorIs(t, err, ErrInvalidName)                                                                                                             // Debe reportar ErrInvalidName.
}

// TestNewUserInvalidTenant verifica la validación de tenant vacío.
func TestNewUserInvalidTenant(t *testing.T) {
	t.Parallel()                                                                                                                                     // Paralelizamos el test.
	_, err := NewUser(uuid.NewString(), "", "Name", "john@example.com", strings.Repeat("a", 60), "", Features{DisplayNameEnabled: true}, helperTime) // Tenant vacío.
	require.ErrorIs(t, err, ErrInvalidTenantID)                                                                                                      // Debe fallar con ErrInvalidTenantID.
}

// TestNewUserInvalidID valida que IDs incorrectos no se aceptan.
func TestNewUserInvalidID(t *testing.T) {
	t.Parallel()                                                                                                                                     // Paralelizamos el test.
	_, err := NewUser("not-uuid", "tenant", "Name", "john@example.com", strings.Repeat("a", 60), "", Features{DisplayNameEnabled: true}, helperTime) // ID inválido.
	require.ErrorIs(t, err, ErrInvalidUserID)                                                                                                        // Error esperado ErrInvalidUserID.
}

// TestNewUserZeroTime verifica que un timestamp vacío se reemplace automáticamente.
func TestNewUserZeroTime(t *testing.T) {
	t.Parallel()                                                                                                                                       // Paralelizamos el test.
	id := uuid.NewString()                                                                                                                             // Generamos un UUID válido.
	before := time.Now().UTC()                                                                                                                         // Guardamos el tiempo previo a la creación.
	user, err := NewUser(id, "Tenant-Z", "Jane Roe", "jane@example.com", strings.Repeat("b", 60), "", Features{DisplayNameEnabled: true}, time.Time{}) // Creamos usuario con timestamp cero.
	require.NoError(t, err)                                                                                                                            // No debe fallar.
	require.NotNil(t, user)                                                                                                                            // Debe retornar instancia válida.
	require.False(t, user.HasDisplayName())                                                                                                            // Sin display name, HasDisplayName es falso.
	require.True(t, user.CreatedAt().After(before) || user.CreatedAt().Equal(before))                                                                  // El timestamp generado debe ser igual o posterior al tiempo previo.
	require.WithinDuration(t, time.Now().UTC(), user.CreatedAt(), 2*time.Second)                                                                       // El timestamp debe estar cercano al tiempo actual.
}

// TestParseHelpers valida los helpers ParseUserID y ParseTenantID.
func TestParseHelpers(t *testing.T) {
	t.Parallel()                                           // Paralelizamos el test.
	rawID := uuid.NewString()                              // Generamos un ID para la prueba.
	parsedID, err := ParseUserID("  " + rawID + "  ")      // Parseamos con espacios.
	require.NoError(t, err)                                // No debe fallar.
	require.Equal(t, UserID(rawID), parsedID)              // El ID debe coincidir.
	_, err = ParseUserID("")                               // Intentamos parsear vacío.
	require.ErrorIs(t, err, ErrInvalidUserID)              // Debe fallar con ErrInvalidUserID.
	parsedTenant, err := ParseTenantID("  TeNaNt-123  ")   // Parseamos tenant con mayúsculas/espacios.
	require.NoError(t, err)                                // No debe fallar.
	require.Equal(t, TenantID("tenant-123"), parsedTenant) // Debe normalizarse a minúsculas.
	_, err = ParseTenantID("   ")                          // Tenant vacío luego de trim.
	require.ErrorIs(t, err, ErrInvalidTenantID)            // Debe arrojar ErrInvalidTenantID.
}

// TestParseEmail valida el helper ParseEmail para casos válidos e inválidos.
func TestParseEmail(t *testing.T) {
	t.Parallel()                                       // Paralelizamos el test.
	email, err := ParseEmail("  USER@EXAMPLE.COM  ")   // Parseamos email con espacios y mayúsculas.
	require.NoError(t, err)                            // No debe fallar.
	require.Equal(t, Email("user@example.com"), email) // Debe normalizar a minúsculas.
	_, err = ParseEmail("sin-arroba")                  // Email inválido.
	require.ErrorIs(t, err, ErrInvalidEmail)           // Debe devolver ErrInvalidEmail.
}
