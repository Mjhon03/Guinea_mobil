package infrastructure

import "time"

// userEntity representa la fila de la tabla de usuarios transaccional.
type userEntity struct {
	ID          string    `gorm:"primaryKey;column:id"`   // Identificador del usuario.
	TenantID    string    `gorm:"column:tenant_id;index"` // Tenant al que pertenece.
	Name        string    `gorm:"column:name"`            // Nombre completo.
	Email       string    `gorm:"column:email;index"`     // Email único por tenant.
	Password    string    `gorm:"column:password_hash"`   // Hash de la contraseña.
	DisplayName string    `gorm:"column:display_name"`    // Nombre público opcional.
	CreatedAt   time.Time `gorm:"column:created_at"`      // Fecha de creación.
}

// TableName hace que gorm use el nombre específico de la tabla.
func (userEntity) TableName() string { return "users" }

// userReadEntity modela la proyección usada para lecturas rápidas.
type userReadEntity struct {
	ID          string `gorm:"primaryKey;column:id"`   // Identificador del usuario.
	TenantID    string `gorm:"column:tenant_id;index"` // Tenant asociado.
	Name        string `gorm:"column:name"`            // Nombre.
	Email       string `gorm:"column:email"`           // Email.
	DisplayName string `gorm:"column:display_name"`    // Display name.
}

// TableName establece el nombre de la tabla de proyección.
func (userReadEntity) TableName() string { return "users_read" }

// featureFlagEntity representa banderas configurables por tenant.
type featureFlagEntity struct {
	TenantID string `gorm:"primaryKey;column:tenant_id"` // Tenant al que aplica la bandera.
	Name     string `gorm:"primaryKey;column:name"`      // Nombre de la bandera.
	Enabled  bool   `gorm:"column:enabled"`              // Valor booleano.
}

// TableName personaliza el nombre de la tabla de banderas.
func (featureFlagEntity) TableName() string { return "feature_flags" }

// idempotencyEntity guarda las claves idempotentes procesadas.
type idempotencyEntity struct {
	TenantID  string    `gorm:"primaryKey;column:tenant_id"` // Tenant para el cual aplica la clave.
	Key       string    `gorm:"primaryKey;column:key"`       // Clave idempotente.
	CreatedAt time.Time `gorm:"column:created_at"`           // Momento en que se registró.
}

// TableName define la tabla usada para el store idempotente.
func (idempotencyEntity) TableName() string { return "idempotency_keys" }
