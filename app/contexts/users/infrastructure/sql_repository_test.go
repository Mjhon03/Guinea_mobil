package infrastructure

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// setupTestDB prepara una base sqlite en memoria para pruebas.
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{}) // Abrimos SQLite en memoria (driver pure Go).
	require.NoError(t, err)

	require.NoError(t, db.AutoMigrate(&userEntity{}, &userReadEntity{}, &idempotencyEntity{}, &featureFlagEntity{})) // Ejecutamos migraciones mínimas.

	return db
}

// TestSQLUserRepositorySave verifica que Save persista al usuario en la tabla de escritura.
func TestSQLUserRepositorySave(t *testing.T) {
	db := setupTestDB(t)
	repo := NewSQLUserRepository(db) // Repositorio bajo prueba.

	userID := uuid.NewString()
	user, err := domain.NewUser(userID, "Tenant-A", "Jane Doe", "jane@example.com", strings.Repeat("a", 60), "Jane", domain.Features{DisplayNameEnabled: true}, time.Now().UTC()) // Creamos usuario de dominio.
	require.NoError(t, err)

	require.NoError(t, repo.Save(context.Background(), user)) // Guardamos el usuario.

	var entity userEntity // Consultamos la tabla de escritura.
	require.NoError(t, db.First(&entity, "id = ?", userID).Error)
	require.Equal(t, userID, entity.ID)

	var read userReadEntity // La proyección aún no debe existir (se poblará vía eventos).
	require.Error(t, db.First(&read, "id = ?", userID).Error)
}

// TestSQLUserRepositoryExistsByEmail valida la consulta de unicidad.
func TestSQLUserRepositoryExistsByEmail(t *testing.T) {
	db := setupTestDB(t)
	repo := NewSQLUserRepository(db)

	entity := userEntity{ID: uuid.NewString(), TenantID: "tenant-x", Email: "user@example.com", Name: "User", Password: strings.Repeat("a", 60), CreatedAt: time.Now()}
	require.NoError(t, db.Create(&entity).Error)

	exists, err := repo.ExistsByEmail(context.Background(), domain.TenantID("tenant-x"), domain.Email("user@example.com"))
	require.NoError(t, err)
	require.True(t, exists)

	exists, err = repo.ExistsByEmail(context.Background(), domain.TenantID("tenant-x"), domain.Email("another@example.com"))
	require.NoError(t, err)
	require.False(t, exists)
}

// TestSQLUserReadRepositoryGetByID valida la lectura de la proyección.
func TestSQLUserReadRepositoryGetByID(t *testing.T) {
	db := setupTestDB(t)
	readRepo := NewSQLUserReadRepository(db)

	entity := userReadEntity{ID: uuid.NewString(), TenantID: "tenant-y", Name: "Read", Email: "read@example.com", DisplayName: "RD"}
	require.NoError(t, db.Create(&entity).Error)

	result, err := readRepo.GetByID(context.Background(), domain.TenantID("tenant-y"), domain.UserID(entity.ID))
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, entity.DisplayName, result.DisplayName)
}

// TestSQLIdempotencyStoreStore verifica la inserción de claves idempotentes.
func TestSQLIdempotencyStoreStore(t *testing.T) {
	db := setupTestDB(t)
	store := NewSQLIdempotencyStore(db)

	created, err := store.Store(context.Background(), domain.TenantID("tenant"), "key")
	require.NoError(t, err)
	require.True(t, created)
}

// TestSQLFeatureFlagProvider verifica la consulta de banderas.
func TestSQLFeatureFlagProvider(t *testing.T) {
	db := setupTestDB(t)
	provider := NewSQLFeatureFlagProvider(db)

	flag := featureFlagEntity{TenantID: "tenant", Name: "display_name", Enabled: true}
	require.NoError(t, db.Create(&flag).Error)

	value, err := provider.IsDisplayNameEnabled(context.Background(), domain.TenantID("tenant"))
	require.NoError(t, err)
	require.True(t, value)

	value, err = provider.IsDisplayNameEnabled(context.Background(), domain.TenantID("unknown"))
	require.NoError(t, err)
	require.False(t, value)
}

// TestInMemoryTenantRateLimiter verifica el rate limiter en memoria.
func TestInMemoryTenantRateLimiter(t *testing.T) {
	limiter := NewInMemoryTenantRateLimiter(1, 1) // Una petición por minuto.

	require.NoError(t, limiter.Reserve(context.Background(), domain.TenantID("tenant"), "action")) // Primera llamada pasa.
	require.Error(t, limiter.Reserve(context.Background(), domain.TenantID("tenant"), "action"))   // Segunda inmediatamente debería fallar.
}
