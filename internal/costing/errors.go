package costing

import "errors"

var (
	ErrInvalidInput   = errors.New("datos de costos inválidos")
	ErrInvalidMargins = errors.New("la suma de porcentajes sobre venta debe ser menor al 95%")
	ErrNotFound       = errors.New("receta no encontrada")
)
