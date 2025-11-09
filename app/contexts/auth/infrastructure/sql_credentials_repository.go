package infrastructure

import (
	"context"

	authdomain "github.com/GuineaMobile/backend-init/app/contexts/auth/domain"
	"gorm.io/gorm"
)

type userRow struct {
	ID          string `gorm:"column:id"`
	TenantID    string `gorm:"column:tenant_id"`
	Email       string `gorm:"column:email"`
	Password    string `gorm:"column:password_hash"`
	DisplayName string `gorm:"column:display_name"`
}

func (userRow) TableName() string { return "users" }

// SQLCredentialRepository implementa CredentialRepository sobre GORM.
type SQLCredentialRepository struct {
	db *gorm.DB
}

// NewSQLCredentialRepository crea el repositorio.
func NewSQLCredentialRepository(db *gorm.DB) *SQLCredentialRepository {
	return &SQLCredentialRepository{db: db}
}

// FindByEmail busca las credenciales por tenant y email.
func (r *SQLCredentialRepository) FindByEmail(ctx context.Context, tenant string, email authdomain.Email) (*authdomain.UserCredentials, error) {
	var row userRow
	result := r.db.WithContext(ctx).First(&row, "tenant_id = ? AND email = ?", tenant, email.String())
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &authdomain.UserCredentials{
		UserID:   row.ID,
		TenantID: row.TenantID,
		Email:    authdomain.Email(row.Email),
		Hash:     row.Password,
	}, nil
}
