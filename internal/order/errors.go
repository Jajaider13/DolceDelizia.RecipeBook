package order

import "errors"

var (
	ErrInvalidInput        = errors.New("datos del pedido inválidos")
	ErrNotFound            = errors.New("pedido no encontrado")
	ErrAlreadyInProduction = errors.New("este ítem del pedido ya tiene una tanda de producción iniciada")
)
