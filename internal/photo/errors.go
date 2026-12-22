package photo

import "errors"

var (
	ErrInvalidInput = errors.New("datos de foto inválidos")
	ErrNotFound     = errors.New("foto no encontrada")
	ErrDependency   = errors.New("la receta referenciada no existe")
)
