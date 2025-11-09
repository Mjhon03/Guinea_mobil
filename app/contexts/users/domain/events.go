package domain

import (
	"time"

	"github.com/google/uuid"
)

// UserCreatedEvent representa el hecho de que un usuario fue creado exitosamente.
type UserCreatedEvent struct {
	ID            string    // Identificador único del evento.
	TenantID      string    // Tenant en el que se generó.
	UserID        string    // Identificador del usuario recién creado.
	Name          string    // Nombre del usuario.
	Email         string    // Email asociado.
	DisplayName   string    // Display name, si aplica.
	OccurredAt    time.Time // Momento en que se emitió el evento.
	CorrelationID string    // Identificador para correlacionar con la petición original.
}

// NewUserCreatedEvent construye un evento a partir del agregado usuario.
func NewUserCreatedEvent(user *User, correlationID string, occurredAt time.Time) UserCreatedEvent {
	if occurredAt.IsZero() { // Si no se provee fecha, usamos el instante actual en UTC.
		occurredAt = time.Now().UTC()
	}

	return UserCreatedEvent{ // Retornamos el evento con todos los datos relevantes.
		ID:            uuid.NewString(),
		TenantID:      user.TenantID().String(),
		UserID:        user.ID().String(),
		Name:          user.Name(),
		Email:         user.Email().String(),
		DisplayName:   user.DisplayName(),
		OccurredAt:    occurredAt,
		CorrelationID: correlationID,
	}
}
