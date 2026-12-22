package pantry

import "errors"

var (
	ErrInvalidInput = errors.New("datos de despensa inválidos")
	ErrNotFound     = errors.New("item de despensa no encontrado")
	ErrDependency   = errors.New("el ingrediente referenciado no existe")
)
