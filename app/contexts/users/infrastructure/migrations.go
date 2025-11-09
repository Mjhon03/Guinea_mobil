package infrastructure

import "gorm.io/gorm"

// AutoMigrate ejecuta las migraciones mínimas para la capa de infraestructura users.
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&userEntity{}, &userReadEntity{}, &featureFlagEntity{}, &idempotencyEntity{}) // Ejecutamos automigración sobre todas las tablas relacionadas.
}
