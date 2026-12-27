package client

import "errors"

var (
	ErrNotFound     = errors.New("cliente no encontrado")
	ErrInvalidInput = errors.New("datos de cliente inválidos")
)
