package finance

import "errors"

var (
	ErrInvalidInput = errors.New("datos financieros inválidos")
	ErrNotFound     = errors.New("gasto no encontrado")
)
