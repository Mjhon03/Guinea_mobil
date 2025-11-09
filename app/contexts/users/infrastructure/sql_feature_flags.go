package infrastructure

import (
	"context"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"gorm.io/gorm"
)

// SQLFeatureFlagProvider consulta banderas por tenant desde la base de datos.
type SQLFeatureFlagProvider struct {
	db *gorm.DB // Conexión gorm hacia la tabla de feature flags.
}

// NewSQLFeatureFlagProvider construye el proveedor con la instancia gorm.
func NewSQLFeatureFlagProvider(db *gorm.DB) *SQLFeatureFlagProvider {
	return &SQLFeatureFlagProvider{db: db}
}

// IsDisplayNameEnabled retorna el valor de la bandera `display_name` para el tenant.
func (p *SQLFeatureFlagProvider) IsDisplayNameEnabled(ctx context.Context, tenant domain.TenantID) (bool, error) {
	var entity featureFlagEntity                                                                                  // Entidad donde gorm descargará la fila.
	result := p.db.WithContext(ctx).First(&entity, "tenant_id = ? AND name = ?", tenant.String(), "display_name") // Buscamos la bandera específica.
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound { // Si no existe bandera, asumimos false.
			return false, nil
		}
		return false, result.Error // Cualquier otro error se propaga.
	}
	return entity.Enabled, nil // Retornamos el valor almacenado.
}
