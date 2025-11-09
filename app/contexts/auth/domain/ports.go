package domain

import "context"

// CredentialRepository permite obtener las credenciales almacenadas para un usuario.
type CredentialRepository interface {
	FindByEmail(ctx context.Context, tenant string, email Email) (*UserCredentials, error)
}

// PasswordComparator compara una contraseña en texto plano con su hash.
type PasswordComparator interface {
	Compare(hash string, raw string) error
}
