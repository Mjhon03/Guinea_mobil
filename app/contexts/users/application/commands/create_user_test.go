package commands

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// fixedTime se usa para probar escenarios determinísticos.
var fixedTime = time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)

// fakeUserRepository implementa domain.UserRepository para pruebas.
type fakeUserRepository struct {
	existsResponse bool         // Valor de retorno para ExistsByEmail.
	existsErr      error        // Error opcional para ExistsByEmail.
	saveErr        error        // Error opcional para Save.
	savedUser      *domain.User // Usuario persistido.
	existsCalled   bool         // Bandera para verificar llamada a ExistsByEmail.
	saveCalled     bool         // Bandera para verificar llamada a Save.
}

func (f *fakeUserRepository) Save(ctx context.Context, user *domain.User) error {
	f.saveCalled = true // Registramos que se invocó Save.
	f.savedUser = user  // Guardamos referencia al usuario.
	return f.saveErr    // Retornamos el error configurado (si existe).
}

func (f *fakeUserRepository) ExistsByEmail(ctx context.Context, tenant domain.TenantID, email domain.Email) (bool, error) {
	f.existsCalled = true                // Registramos la invocación.
	return f.existsResponse, f.existsErr // Retornamos la respuesta configurada.
}

// fakeIdempotencyStore implementa domain.IdempotencyStore.
type fakeIdempotencyStore struct {
	created bool  // Valor devuelto por Store.
	err     error // Error opcional de Store.
	called  bool  // Bandera para verificar la invocación.
}

func (f *fakeIdempotencyStore) Store(ctx context.Context, tenant domain.TenantID, key string) (bool, error) {
	f.called = true         // Señalamos que se llamó.
	return f.created, f.err // Retornamos valores simulados.
}

// fakeRateLimiter implementa domain.RateLimiterPort.
type fakeRateLimiter struct {
	err    error // Error opcional.
	called bool  // Bandera de invocación.
}

func (f *fakeRateLimiter) Reserve(ctx context.Context, tenant domain.TenantID, action string) error {
	f.called = true // Registramos la llamada.
	return f.err    // Devolvemos el error configurado.
}

// fakeFeatureFlags implementa domain.FeatureFlagProvider.
type fakeFeatureFlags struct {
	value  bool  // Valor retornado para la bandera.
	err    error // Error opcional.
	called bool  // Bandera de invocación.
}

func (f *fakeFeatureFlags) IsDisplayNameEnabled(ctx context.Context, tenant domain.TenantID) (bool, error) {
	f.called = true // Registramos la llamada.
	return f.value, f.err
}

// fakePublisher implementa UserEventPublisher.
type fakePublisher struct {
	event  domain.UserCreatedEvent // Evento publicado.
	err    error                   // Error opcional.
	called bool                    // Bandera de invocación.
}

func (f *fakePublisher) PublishUserCreated(ctx context.Context, event domain.UserCreatedEvent) error {
	f.called = true // Registramos la invocación.
	f.event = event // Guardamos copia del evento.
	return f.err    // Devolvemos el error configurado.
}

// helperCommand construye un comando válido para pruebas.
func helperCommand() CreateUserCommand {
	return CreateUserCommand{ // Retornamos el comando base.
		RequestID:      "req-123",
		IdempotencyKey: "key-123",
		TenantID:       "Tenant-X",
		UserID:         uuid.NewString(),
		Name:           "Alice Example",
		Email:          "alice@example.com",
		PasswordHash:   strings.Repeat("p", 60),
		DisplayName:    "Ali",
		IssuedAt:       fixedTime,
	}
}

// TestCreateUserHandlerHandleSuccess valida el flujo exitoso.
func TestCreateUserHandlerHandleSuccess(t *testing.T) {
	t.Parallel() // Permite ejecutar en paralelo con otros tests.

	repo := &fakeUserRepository{existsResponse: false}                    // Repositorio que confirma que el email no existe.
	idempo := &fakeIdempotencyStore{created: true}                        // Almacén idempotente que indica que la clave es nueva.
	rate := &fakeRateLimiter{}                                            // Rate limiter sin errores.
	flags := &fakeFeatureFlags{value: true}                               // Feature flag habilitada.
	publisher := &fakePublisher{}                                         // Publicador que captura el evento.
	handler := NewCreateUserHandler(repo, idempo, rate, flags, publisher) // Construimos el handler con fakes.

	cmd := helperCommand()                                                    // Obtenemos un comando válido.
	result, err := handler.Handle(context.Background(), cmd)                  // Ejecutamos el handler.
	require.NoError(t, err)                                                   // No debe fallar.
	require.False(t, result.AlreadyHandled)                                   // Debe indicar que no estaba procesado.
	require.NotNil(t, result.User)                                            // Debe retornar el usuario.
	require.True(t, repo.saveCalled)                                          // Se debió persistir el usuario.
	require.True(t, publisher.called)                                         // Se debió publicar el evento.
	require.Equal(t, cmd.RequestID, publisher.event.CorrelationID)            // El evento conserva el correlation ID.
	require.Equal(t, strings.ToLower(cmd.TenantID), publisher.event.TenantID) // Tenant en evento debe aparecer en minúsculas.
}

// TestCreateUserHandlerHandleDuplicateEmail verifica que se informe el error de email duplicado.
func TestCreateUserHandlerHandleDuplicateEmail(t *testing.T) {
	t.Parallel() // Paralelizamos el test.

	repo := &fakeUserRepository{existsResponse: true} // Simulamos email existente.
	idempo := &fakeIdempotencyStore{created: true}    // Clave nueva.
	rate := &fakeRateLimiter{}
	flags := &fakeFeatureFlags{}
	publisher := &fakePublisher{}
	handler := NewCreateUserHandler(repo, idempo, rate, flags, publisher)

	cmd := helperCommand()                              // Comando base.
	_, err := handler.Handle(context.Background(), cmd) // Ejecutamos.
	require.ErrorIs(t, err, domain.ErrEmailAlreadyUsed) // Debe devolver el error de dominio.
	require.False(t, repo.saveCalled)                   // No debe persistir.
	require.False(t, publisher.called)                  // Tampoco publicar evento.
}

// TestCreateUserHandlerHandleIdempotent verifica que no se repitan efectos.
func TestCreateUserHandlerHandleIdempotent(t *testing.T) {
	t.Parallel()

	repo := &fakeUserRepository{}
	idempo := &fakeIdempotencyStore{created: false} // Indica que el comando ya se procesó.
	rate := &fakeRateLimiter{}
	flags := &fakeFeatureFlags{}
	publisher := &fakePublisher{}
	handler := NewCreateUserHandler(repo, idempo, rate, flags, publisher)

	cmd := helperCommand()
	result, err := handler.Handle(context.Background(), cmd)
	require.NoError(t, err)                // No debe ser error.
	require.True(t, result.AlreadyHandled) // Debe marcar que ya estaba procesado.
	require.Nil(t, result.User)            // No retorna usuario nuevo.
	require.False(t, repo.saveCalled)      // No persiste.
	require.False(t, rate.called)          // No consume rate limit.
	require.False(t, publisher.called)     // No publica evento.
}

// TestCreateUserHandlerHandleRateLimitError valida la propagación de errores del rate limiter.
func TestCreateUserHandlerHandleRateLimitError(t *testing.T) {
	t.Parallel()

	repo := &fakeUserRepository{}
	idempo := &fakeIdempotencyStore{created: true}
	rate := &fakeRateLimiter{err: errors.New("rate limited")} // El rate limiter devuelve error.
	flags := &fakeFeatureFlags{}
	publisher := &fakePublisher{}
	handler := NewCreateUserHandler(repo, idempo, rate, flags, publisher)

	cmd := helperCommand()
	_, err := handler.Handle(context.Background(), cmd)
	require.Error(t, err)              // Debe regresar error.
	require.False(t, repo.saveCalled)  // No debe persistir.
	require.False(t, publisher.called) // No dispara evento.
}

// TestCreateUserHandlerHandleMissingIdempotencyKey asegura que se valida la clave requerida.
func TestCreateUserHandlerHandleMissingIdempotencyKey(t *testing.T) {
	t.Parallel()

	repo := &fakeUserRepository{}
	idempo := &fakeIdempotencyStore{}
	rate := &fakeRateLimiter{}
	flags := &fakeFeatureFlags{}
	publisher := &fakePublisher{}
	handler := NewCreateUserHandler(repo, idempo, rate, flags, publisher)

	cmd := helperCommand()
	cmd.IdempotencyKey = "" // Forzamos comando sin clave.
	_, err := handler.Handle(context.Background(), cmd)
	require.ErrorIs(t, err, ErrMissingIdempotencyKey) // Debe regresar el error esperado.
	require.False(t, idempo.called)                   // No llega a tocar el almacén.
}
