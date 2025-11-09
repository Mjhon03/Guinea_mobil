package domain

import (
	"context"
)

// Authenticator encapsula la lógica de autenticación.
type Authenticator struct {
	repo       CredentialRepository // Fuente de credenciales almacenadas.
	comparator PasswordComparator   // Comparador de contraseñas.
}

// NewAuthenticator crea un nuevo autenticador.
func NewAuthenticator(repo CredentialRepository, comparator PasswordComparator) *Authenticator {
	return &Authenticator{
		repo:       repo,
		comparator: comparator,
	}
}

// Authenticate verifica si las credenciales son válidas.
func (a *Authenticator) Authenticate(ctx context.Context, tenant string, emailRaw string, password string) (*UserCredentials, error) {
	tenantID, ok := normalize(tenant) // Validamos tenant.
	if !ok {
		return nil, ErrValidation
	}

	email, err := ParseEmail(emailRaw) // Validamos email.
	if err != nil {
		return nil, err
	}

	if _, ok := normalize(password); !ok { // Contraseña vacía no se permite.
		return nil, ErrValidation
	}

	credentials, err := a.repo.FindByEmail(ctx, tenantID, email)
	if err != nil {
		return nil, err
	}
	if credentials == nil {
		return nil, ErrInvalidCredentials
	}

	if err := a.comparator.Compare(credentials.Hash, password); err != nil {
		return nil, ErrInvalidCredentials
	}

	return credentials, nil
}
