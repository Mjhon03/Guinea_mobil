package queries

import (
	"context"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
)

// GetUserByIDQuery representa una consulta para obtener usuarios por identificador.
type GetUserByIDQuery struct {
	TenantID string // Tenant al que pertenece el usuario.
	UserID   string // Identificador del usuario buscado.
}

// GetUserByIDHandler usa la proyección de lectura para resolver la consulta.
type GetUserByIDHandler struct {
	readRepo domain.UserReadRepository // Repositorio orientado a lecturas.
}

// NewGetUserByIDHandler fabrica el handler con sus dependencias.
func NewGetUserByIDHandler(readRepo domain.UserReadRepository) *GetUserByIDHandler {
	return &GetUserByIDHandler{ // Retornamos la instancia.
		readRepo: readRepo,
	}
}

// Handle ejecuta la consulta validando los identificadores recibidos.
func (h *GetUserByIDHandler) Handle(ctx context.Context, query GetUserByIDQuery) (*domain.UserReadModel, error) {
	tenantID, err := domain.ParseTenantID(query.TenantID) // Normalizamos tenant.
	if err != nil {
		return nil, err
	}

	userID, err := domain.ParseUserID(query.UserID) // Normalizamos el ID del usuario.
	if err != nil {
		return nil, err
	}

	return h.readRepo.GetByID(ctx, tenantID, userID) // Delegamos en el repositorio de lectura.
}
