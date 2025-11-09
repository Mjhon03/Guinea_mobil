package infrastructure

import (
	"context"
	"testing"

	authdomain "github.com/GuineaMobile/backend-init/app/contexts/auth/domain"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func setupAuthTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file:auth?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&userRow{}))
	return db
}

func TestSQLCredentialRepositoryFindByEmail(t *testing.T) {
	db := setupAuthTestDB(t)
	repo := NewSQLCredentialRepository(db)

	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.DefaultCost)
	require.NoError(t, err)

	row := userRow{
		ID:       uuid.NewString(),
		TenantID: "tenant-a",
		Email:    "user@example.com",
		Password: string(hash),
	}
	require.NoError(t, db.Create(&row).Error)

	cred, err := repo.FindByEmail(context.Background(), "tenant-a", authdomain.Email("user@example.com"))
	require.NoError(t, err)
	require.NotNil(t, cred)
	require.Equal(t, row.ID, cred.UserID)
}

func TestBcryptComparator(t *testing.T) {
	comparator := NewBcryptComparator()
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.DefaultCost)
	require.NoError(t, err)

	require.NoError(t, comparator.Compare(string(hash), "secret"))
	require.Error(t, comparator.Compare(string(hash), "wrong"))
}
