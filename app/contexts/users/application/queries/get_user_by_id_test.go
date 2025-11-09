package queries

import (
	"context"
	"testing"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// fakeReadRepo implementa UserReadRepository para pruebas.
type fakeReadRepo struct {
	model *domain.UserReadModel // Proyección a devolver.
	err   error                 // Error opcional a retornar.
}

func (f *fakeReadRepo) GetByID(ctx context.Context, tenant domain.TenantID, id domain.UserID) (*domain.UserReadModel, error) {
	return f.model, f.err // Devolvemos los valores configurados.
}

// TestGetUserByIDHandlerHandleSuccess valida el flujo exitoso del handler.
func TestGetUserByIDHandlerHandleSuccess(t *testing.T) {
	t.Parallel()

	model := &domain.UserReadModel{ // Proyección simulada.
		ID:          uuid.NewString(),
		TenantID:    "tenant-a",
		Name:        "Jane Doe",
		Email:       "jane@example.com",
		DisplayName: "Jane",
	}
	readRepo := &fakeReadRepo{model: model}                           // Repositorio fake.
	handler := NewGetUserByIDHandler(readRepo)                        // Construimos el handler.
	query := GetUserByIDQuery{TenantID: "Tenant-A", UserID: model.ID} // Consulta válida.

	result, err := handler.Handle(context.Background(), query) // Ejecutamos.
	require.NoError(t, err)                                    // No debe fallar.
	require.Equal(t, model, result)                            // Debe retornar la proyección simulada.
}

// TestGetUserByIDHandlerHandleInvalidID valida que un ID inválido falle.
func TestGetUserByIDHandlerHandleInvalidID(t *testing.T) {
	t.Parallel()

	readRepo := &fakeReadRepo{}                                       // Repositorio dummy.
	handler := NewGetUserByIDHandler(readRepo)                        // Handler bajo prueba.
	query := GetUserByIDQuery{TenantID: "tenant", UserID: "not-uuid"} // ID inválido.

	result, err := handler.Handle(context.Background(), query) // Ejecutamos.
	require.Nil(t, result)                                     // No debe devolver proyección.
	require.ErrorIs(t, err, domain.ErrInvalidUserID)           // Debe propagar el error.
}
