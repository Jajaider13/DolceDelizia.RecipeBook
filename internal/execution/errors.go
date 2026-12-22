package execution

import "errors"

var (
	ErrNotFound      = errors.New("ejecución no encontrada")
	ErrInvalidInput  = errors.New("datos inválidos")
	ErrInvalidStatus = errors.New("la ejecución ya fue cerrada y no puede modificarse")
)
