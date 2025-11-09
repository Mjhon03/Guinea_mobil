package infrastructure

import "golang.org/x/crypto/bcrypt"

// BcryptComparator usa bcrypt para comparar contraseñas.
type BcryptComparator struct{}

// NewBcryptComparator construye el comparador.
func NewBcryptComparator() *BcryptComparator {
	return &BcryptComparator{}
}

// Compare verifica si el hash corresponde a la contraseña en texto plano.
func (BcryptComparator) Compare(hash string, raw string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(raw))
}
