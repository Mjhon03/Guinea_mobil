package infrastructure

import (
	"context"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UserProjectionUpdater mantiene la proyección de lectura en sincronía con los eventos.
type UserProjectionUpdater struct {
	db *gorm.DB // Conexión a la base de datos de lectura.
}

// NewUserProjectionUpdater crea el updater con la instancia de gorm.
func NewUserProjectionUpdater(db *gorm.DB) *UserProjectionUpdater {
	return &UserProjectionUpdater{db: db}
}

// ApplyUserCreated inserta/actualiza la proyección ante un evento UserCreated.
func (u *UserProjectionUpdater) ApplyUserCreated(ctx context.Context, event domain.UserCreatedEvent) error {
	entity := userReadEntity{ // Construimos la entidad de lectura.
		ID:          event.UserID,
		TenantID:    event.TenantID,
		Name:        event.Name,
		Email:       event.Email,
		DisplayName: event.DisplayName,
	}

	return u.db.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true, // En caso de existir, actualizamos todos los campos.
	}).Create(&entity).Error
}
