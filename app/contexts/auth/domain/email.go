package domain

import "regexp"

// Email representa una dirección de correo validada.
type Email string

var emailRegex = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// ParseEmail valida y normaliza una dirección de correo.
func ParseEmail(raw string) (Email, error) {
	clean, ok := normalize(raw)
	if !ok || !emailRegex.MatchString(clean) {
		return "", ErrValidation
	}
	return Email(clean), nil
}

// String retorna el valor string del correo.
func (e Email) String() string {
	return string(e)
}
