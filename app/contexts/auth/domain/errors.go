package domain

import "errors"

// ErrInvalidCredentials se devuelve cuando el correo o contraseña son incorrectos.
var ErrInvalidCredentials = errors.New("auth.domain: credenciales inválidas")

// ErrValidation indica que los datos recibidos son inválidos.
var ErrValidation = errors.New("auth.domain: datos inválidos")
