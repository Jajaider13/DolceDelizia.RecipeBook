package ingredient

import "errors"

var (
	ErrNotFound      = errors.New("ingrediente no encontrado")
	ErrAlreadyExists = errors.New("ya existe un ingrediente con ese nombre")
	ErrInUse         = errors.New("el ingrediente está en uso en una o más recetas")
	ErrInvalidInput  = errors.New("datos inválidos")
)
