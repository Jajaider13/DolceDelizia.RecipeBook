package upcoming

import "errors"

var (
	ErrInvalidInput = errors.New("datos de próxima creación inválidos")
	ErrNotFound     = errors.New("próxima creación no encontrada")
	ErrDependency   = errors.New("la receta referenciada no existe")
)
