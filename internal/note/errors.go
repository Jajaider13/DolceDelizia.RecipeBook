package note

import "errors"

var (
	ErrInvalidInput = errors.New("datos de nota inválidos")
	ErrNotFound     = errors.New("nota no encontrada")
	ErrDependency   = errors.New("la receta referenciada no existe")
)
