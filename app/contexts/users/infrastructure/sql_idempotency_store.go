package infrastructure

import (
	"context"
	"time"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SQLIdempotencyStore persiste claves idempotentes en la base de datos.
type SQLIdempotencyStore struct {
	db *gorm.DB // Conexión gorm utilizada para almacenar las claves.
}

// NewSQLIdempotencyStore crea el store con la instancia de gorm.
func NewSQLIdempotencyStore(db *gorm.DB) *SQLIdempotencyStore {
	return &SQLIdempotencyStore{db: db} // Retornamos el store inicializado.
}

// Store inserta la clave idempotente y retorna true si fue creada en esta llamada.
func (s *SQLIdempotencyStore) Store(ctx context.Context, tenant domain.TenantID, key string) (bool, error) {
	entry := idempotencyEntity{ // Construimos la entidad persistible.
		TenantID:  tenant.String(),
		Key:       key,
		CreatedAt: time.Now().UTC(),
	}

	result := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		DoNothing: true, // Ignoramos el error si la clave ya existía.
	}).Create(&entry) // Intentamos insertar la fila.
	if result.Error != nil { // Si hubo error, lo propagamos.
		return false, result.Error
	}

	return result.RowsAffected > 0, nil // Retornamos true si realmente se insertó.
}
