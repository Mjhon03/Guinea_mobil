package domain

import "errors"

// ErrInvalidUserID indica que el identificador del usuario no es válido.
var ErrInvalidUserID = errors.New("users.domain: invalid user id")

// ErrInvalidTenantID indica que el tenant recibido no es apto.
var ErrInvalidTenantID = errors.New("users.domain: invalid tenant id")

// ErrInvalidName indica que el nombre del usuario viola las reglas del dominio.
var ErrInvalidName = errors.New("users.domain: invalid name")

// ErrInvalidEmail indica que el email no pasa las validaciones de formato.
var ErrInvalidEmail = errors.New("users.domain: invalid email")

// ErrInvalidPasswordHash indica que el hash de contraseña no cumple la política mínima.
var ErrInvalidPasswordHash = errors.New("users.domain: invalid password hash")

// ErrDisplayNameNotAllowed se devuelve cuando se intenta asignar display name sin tener la bandera habilitada.
var ErrDisplayNameNotAllowed = errors.New("users.domain: display name not allowed")

// ErrEmailAlreadyUsed indica que el email ya está asociado a otro usuario dentro del mismo tenant.
var ErrEmailAlreadyUsed = errors.New("users.domain: email already used")
