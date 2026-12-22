package note

import (
	"context"
	"fmt"
	"strings"
)

type Store interface {
	Create(ctx context.Context, input CreateInput) (*Note, error)
	GetByID(ctx context.Context, id int64) (*Note, error)
	List(ctx context.Context, params ListParams) ([]Note, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*Note, error)
	Delete(ctx context.Context, id int64) error
}

type Service struct {
	repo Store
}

func NewService(repo Store) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*Note, error) {
	input.Titulo = strings.TrimSpace(input.Titulo)
	if input.Titulo == "" {
		return nil, fmt.Errorf("%w: el título es obligatorio", ErrInvalidInput)
	}
	input.Contenido = strings.TrimSpace(input.Contenido)
	input.Etiqueta = strings.TrimSpace(input.Etiqueta)
	if input.RecetaID != nil && *input.RecetaID <= 0 {
		return nil, fmt.Errorf("%w: receta_id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.Create(ctx, input)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Note, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, params ListParams) ([]Note, error) {
	if params.Limit <= 0 || params.Limit > 200 {
		params.Limit = 100
	}
	if params.Offset < 0 {
		params.Offset = 0
	}
	params.Etiqueta = strings.TrimSpace(params.Etiqueta)
	params.Query = strings.TrimSpace(params.Query)
	return s.repo.List(ctx, params)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*Note, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	if input.Titulo == nil &&
		input.Contenido == nil &&
		input.Etiqueta == nil &&
		input.RecetaID == nil &&
		!input.ClearRecetaID &&
		input.Fijada == nil {
		return nil, fmt.Errorf("%w: debes enviar al menos un campo para actualizar", ErrInvalidInput)
	}
	if input.Titulo != nil {
		clean := strings.TrimSpace(*input.Titulo)
		if clean == "" {
			return nil, fmt.Errorf("%w: el título no puede estar vacío", ErrInvalidInput)
		}
		input.Titulo = &clean
	}
	if input.Contenido != nil {
		clean := strings.TrimSpace(*input.Contenido)
		input.Contenido = &clean
	}
	if input.Etiqueta != nil {
		clean := strings.TrimSpace(*input.Etiqueta)
		input.Etiqueta = &clean
	}
	if input.RecetaID != nil && *input.RecetaID <= 0 {
		return nil, fmt.Errorf("%w: receta_id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.Update(ctx, id, input)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}
