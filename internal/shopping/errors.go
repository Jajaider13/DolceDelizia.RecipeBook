package shopping

import "errors"

var (
	ErrInvalidInput = errors.New("datos de lista de compras inválidos")
	ErrNotFound     = errors.New("recurso no encontrado")
)
