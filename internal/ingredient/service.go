package ingredient

import (
	"context"
	"fmt"
	"strings"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*Ingredient, error) {
	input.Nombre = strings.TrimSpace(input.Nombre)
	if input.Nombre == "" {
		return nil, fmt.Errorf("%w: el nombre es obligatorio", ErrInvalidInput)
	}

	input.UnidadBase = strings.TrimSpace(input.UnidadBase)
	if input.Nombre == "" {
		return nil, fmt.Errorf("%w: la unidad_base es obligatoria", ErrInvalidInput)
	}

	if !isValidUnit(input.UnidadBase) {
		return nil, fmt.Errorf("%w: unidad_base debe ser 'g', 'ml' o 'ud'", ErrInvalidInput)
	}

	return s.repo.Create(ctx, input)
}

func (s *Service) List(ctx context.Context, params PaginateParams) ([]Ingredient, error) {
	if params.Limit <= 0 || params.Limit > 500 {
		params.Limit = 200
	}
	if params.Offset < 0 {
		params.Offset = 0
	}

	return s.repo.List(ctx, params)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Ingredient, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*Ingredient, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}

	if input.Nombre == nil && input.UnidadBase == nil {
		return nil, fmt.Errorf("%w: debes enviar al menos un campo para actualizar", ErrInvalidInput)
	}

	if input.Nombre != nil {
		clean := strings.TrimSpace(*input.Nombre)
		if clean == "" {
			return nil, fmt.Errorf("%w: el nombre no puede estar vacío", ErrInvalidInput)
		}
		input.Nombre = &clean
	}

	if input.UnidadBase != nil {
		clean := strings.ToLower(strings.TrimSpace(*input.UnidadBase))
		if !isValidUnit(clean) {
			return nil, fmt.Errorf("%w: unidad_base debe ser 'g', 'ml' o 'ud'", ErrInvalidInput)
		}
		input.UnidadBase = &clean
	}

	return s.repo.Update(ctx, id, input)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func isValidUnit(u string) bool {
	switch u {
	case "g", "ml", "ud":
		return true
	default:
		return false
	}
}
