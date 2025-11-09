package infrastructure

import (
	"context"

	"github.com/GuineaMobile/backend-init/app/contexts/users/application/commands"
	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"github.com/rs/zerolog"
)

// ImmediateUserPublisher aplica la proyección y registra el evento inmediatamente.
type ImmediateUserPublisher struct {
	projection *UserProjectionUpdater // Referencia para mantener la proyección al día.
	log        zerolog.Logger         // Logger para dejar trazabilidad.
}

// NewImmediateUserPublisher crea el publicador sincrónico.
func NewImmediateUserPublisher(projection *UserProjectionUpdater, log zerolog.Logger) *ImmediateUserPublisher {
	return &ImmediateUserPublisher{
		projection: projection,
		log:        log,
	}
}

// PublishUserCreated aplica el evento al read model y lo deja registrado.
func (p *ImmediateUserPublisher) PublishUserCreated(ctx context.Context, event domain.UserCreatedEvent) error {
	if err := p.projection.ApplyUserCreated(ctx, event); err != nil { // Sincronizamos la proyección.
		return err
	}
	p.log.Info().Str("user_id", event.UserID).Str("tenant_id", event.TenantID).Msg("user created event handled") // Registramos el evento.
	return nil
}

// Garantizamos que cumple la interfaz esperada por la capa de aplicación.
var _ commands.UserEventPublisher = (*ImmediateUserPublisher)(nil)
