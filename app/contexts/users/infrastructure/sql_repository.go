package infrastructure

import (
	"context"
	"errors"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SQLUserRepository implementa domain.UserRepository sobre GORM.
type SQLUserRepository struct {
	db *gorm.DB // Conexión a la base de datos transaccional.
}

// NewSQLUserRepository crea el repositorio con la instancia de GORM.
func NewSQLUserRepository(db *gorm.DB) *SQLUserRepository {
	return &SQLUserRepository{db: db} // Retornamos el repositorio listo.
}

// Save inserta o actualiza un usuario en la tabla de dominio.
func (r *SQLUserRepository) Save(ctx context.Context, user *domain.User) error {
	entity := userEntity{ // Convertimos el agregado a entidad persistible.
		ID:          user.ID().String(),       // ID del usuario.
		TenantID:    user.TenantID().String(), // Tenant asociado.
		Name:        user.Name(),              // Nombre.
		Email:       user.Email().String(),    // Email.
		Password:    user.Password().String(), // Hash.
		DisplayName: user.DisplayName(),       // Display name.
		CreatedAt:   user.CreatedAt(),         // Fecha creación.
	}

	if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true, // En caso de conflicto, actualizamos todos los campos (idempotencia natural).
	}).Create(&entity).Error; err != nil {
		return err // Propagamos el error de la BD.
	}

	return nil // La proyección se actualizará de manera asíncrona vía eventos.
}

// ExistsByEmail verifica si hay algún usuario con el email dado en el tenant.
func (r *SQLUserRepository) ExistsByEmail(ctx context.Context, tenant domain.TenantID, email domain.Email) (bool, error) {
	var count int64                                                                                                           // Recipiente para el conteo.
	query := r.db.WithContext(ctx).Model(&userEntity{}).Where("tenant_id = ? AND email = ?", tenant.String(), email.String()) // Construimos la consulta.
	if err := query.Count(&count).Error; err != nil {                                                                         // Ejecutamos COUNT.
		return false, err // Propagamos errores de la base.
	}
	return count > 0, nil // Retornamos true si existe al menos uno.
}

// SQLUserReadRepository implementa domain.UserReadRepository sobre GORM.
type SQLUserReadRepository struct {
	db *gorm.DB // Conexión a la base de datos de lectura (puede ser la misma).
}

// NewSQLUserReadRepository crea el repositorio de lectura.
func NewSQLUserReadRepository(db *gorm.DB) *SQLUserReadRepository {
	return &SQLUserReadRepository{db: db}
}

// GetByID recupera un usuario proyectado por ID y tenant.
func (r *SQLUserReadRepository) GetByID(ctx context.Context, tenant domain.TenantID, id domain.UserID) (*domain.UserReadModel, error) {
	var entity userReadEntity                                                                                // Entidad donde gorm descargará la fila.
	result := r.db.WithContext(ctx).First(&entity, "tenant_id = ? AND id = ?", tenant.String(), id.String()) // Ejecutamos la consulta.
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {                                                     // Si no se encontró registro.
		return nil, nil // Retornamos nil sin error (el handler decidirá qué hacer).
	}
	if result.Error != nil { // Cualquier otro error.
		return nil, result.Error // Lo propagamos.
	}

	return &domain.UserReadModel{ // Convertimos a modelo de dominio.
		ID:          entity.ID,
		TenantID:    entity.TenantID,
		Name:        entity.Name,
		Email:       entity.Email,
		DisplayName: entity.DisplayName,
	}, nil
}
