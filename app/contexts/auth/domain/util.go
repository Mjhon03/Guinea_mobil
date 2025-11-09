package domain

import "strings"

// normalize recorta espacios y valida que el resultado no quede vacío.
func normalize(value string) (string, bool) {
	clean := strings.TrimSpace(value)
	if clean == "" {
		return "", false
	}
	return clean, true
}
