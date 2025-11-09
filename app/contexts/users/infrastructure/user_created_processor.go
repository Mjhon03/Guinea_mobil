package infrastructure

import (
	"context"
	"encoding/json"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
)

// UserCreatedEventProcessor procesa mensajes UserCreated y actualiza la proyección.
type UserCreatedEventProcessor struct {
	projection  *UserProjectionUpdater  // Updater de la proyección.
	idempotency domain.IdempotencyStore // Store para evitar procesar eventos duplicados.
}

// NewUserCreatedEventProcessor crea el procesador con sus dependencias.
func NewUserCreatedEventProcessor(projection *UserProjectionUpdater, idempotency domain.IdempotencyStore) *UserCreatedEventProcessor {
	return &UserCreatedEventProcessor{
		projection:  projection,
		idempotency: idempotency,
	}
}

// Process consume el payload JSON, asegura idempotencia y aplica el evento.
func (p *UserCreatedEventProcessor) Process(ctx context.Context, payload []byte) error {
	var event domain.UserCreatedEvent
	if err := json.Unmarshal(payload, &event); err != nil { // Convertimos el mensaje JSON al evento de dominio.
		return err
	}

	tenantID, err := domain.ParseTenantID(event.TenantID) // Normalizamos tenant.
	if err != nil {
		return err
	}

	key := "event:user_created:" + event.ID // Clave idempotente para el evento.

	created, err := p.idempotency.Store(ctx, tenantID, key) // Intentamos registrar el evento.
	if err != nil {
		return err
	}
	if !created { // Si ya existe, no procesamos nuevamente.
		return nil
	}

	return p.projection.ApplyUserCreated(ctx, event) // Actualizamos la proyección.
}
