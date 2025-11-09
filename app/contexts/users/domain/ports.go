package domain

import "context"

// UserReadModel representa la proyección usada para consultas rápidas.
type UserReadModel struct {
	ID          string // ID público del usuario.
	TenantID    string // Tenant al que pertenece.
	Name        string // Nombre completo.
	Email       string // Email principal.
	DisplayName string // Nombre opcional según bandera.
}

// UserRepository define las operaciones sobre el modelo de escritura del dominio.
type UserRepository interface {
	Save(ctx context.Context, user *User) error                                    // Persiste o actualiza un usuario en el almacenamiento de dominio.
	ExistsByEmail(ctx context.Context, tenant TenantID, email Email) (bool, error) // Verifica si ya existe un usuario con el email en el tenant.
}

// UserReadRepository expone consultas sobre la proyección.
type UserReadRepository interface {
	GetByID(ctx context.Context, tenant TenantID, id UserID) (*UserReadModel, error) // Obtiene un usuario preparado para lectura rápida.
}

// IdempotencyStore permite asegurar que comandos repetidos no generen efectos duplicados.
type IdempotencyStore interface {
	Store(ctx context.Context, tenant TenantID, key string) (created bool, err error) // Guarda la clave y retorna si fue creada en esta llamada.
}

// FeatureFlagProvider expone el valor de banderas por tenant.
type FeatureFlagProvider interface {
	IsDisplayNameEnabled(ctx context.Context, tenant TenantID) (bool, error) // Devuelve si el display name está habilitado para el tenant.
}

// RateLimiterPort se usa para validar cuotas antes de ejecutar comandos sensibles.
type RateLimiterPort interface {
	Reserve(ctx context.Context, tenant TenantID, action string) error // Reserva una unidad de cuota para la acción indicada.
}
