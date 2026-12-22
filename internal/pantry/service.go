package pantry

import (
	"context"
	"fmt"
	"math"
	"strings"
)

type Store interface {
	Create(ctx context.Context, input CreateInput) (*Item, error)
	GetByID(ctx context.Context, id int64) (*Item, error)
	List(ctx context.Context, params ListParams) ([]Item, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*Item, error)
	SetQuantity(ctx context.Context, id int64, qty float64) (*Item, error)
	Delete(ctx context.Context, id int64) error
}

type Service struct {
	repo Store
}

func NewService(repo Store) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*Item, error) {
	input.Nombre = strings.TrimSpace(input.Nombre)
	if input.Nombre == "" {
		return nil, fmt.Errorf("%w: el nombre es obligatorio", ErrInvalidInput)
	}

	input.Categoria = strings.ToLower(strings.TrimSpace(input.Categoria))
	if input.Categoria == "" {
		input.Categoria = "otros"
	}
	if !isValidCategory(input.Categoria) {
		return nil, fmt.Errorf("%w: categoria debe ser 'lacteos', 'reposteria', 'frutas', 'galletas' u 'otros'", ErrInvalidInput)
	}

	if input.Cantidad < 0 {
		return nil, fmt.Errorf("%w: cantidad no puede ser negativa", ErrInvalidInput)
	}
	if input.PuntoReorden < 0 {
		return nil, fmt.Errorf("%w: punto_reorden no puede ser negativo", ErrInvalidInput)
	}

	input.Unidad = strings.TrimSpace(input.Unidad)
	if input.Unidad == "" {
		input.Unidad = "ud"
	}
	input.Notas = strings.TrimSpace(input.Notas)

	if input.IngredienteID != nil && *input.IngredienteID <= 0 {
		return nil, fmt.Errorf("%w: ingrediente_id debe ser mayor a 0", ErrInvalidInput)
	}

	return s.repo.Create(ctx, input)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Item, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, params ListParams) ([]Item, error) {
	if params.Limit <= 0 || params.Limit > 200 {
		params.Limit = 100
	}
	if params.Offset < 0 {
		params.Offset = 0
	}
	params.Categoria = strings.ToLower(strings.TrimSpace(params.Categoria))
	params.Query = strings.TrimSpace(params.Query)
	return s.repo.List(ctx, params)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*Item, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	if !input.ClearIngredienteID &&
		input.IngredienteID == nil &&
		input.Nombre == nil &&
		input.Categoria == nil &&
		input.Cantidad == nil &&
		input.Unidad == nil &&
		input.PuntoReorden == nil &&
		input.Notas == nil {
		return nil, fmt.Errorf("%w: debes enviar al menos un campo para actualizar", ErrInvalidInput)
	}

	if input.IngredienteID != nil && *input.IngredienteID <= 0 {
		return nil, fmt.Errorf("%w: ingrediente_id debe ser mayor a 0", ErrInvalidInput)
	}
	if input.Nombre != nil {
		clean := strings.TrimSpace(*input.Nombre)
		if clean == "" {
			return nil, fmt.Errorf("%w: el nombre no puede estar vacío", ErrInvalidInput)
		}
		input.Nombre = &clean
	}
	if input.Categoria != nil {
		clean := strings.ToLower(strings.TrimSpace(*input.Categoria))
		if !isValidCategory(clean) {
			return nil, fmt.Errorf("%w: categoria debe ser 'lacteos', 'reposteria', 'frutas', 'galletas' u 'otros'", ErrInvalidInput)
		}
		input.Categoria = &clean
	}
	if input.Cantidad != nil && *input.Cantidad < 0 {
		return nil, fmt.Errorf("%w: cantidad no puede ser negativa", ErrInvalidInput)
	}
	if input.Unidad != nil {
		clean := strings.TrimSpace(*input.Unidad)
		if clean == "" {
			return nil, fmt.Errorf("%w: unidad no puede estar vacía", ErrInvalidInput)
		}
		input.Unidad = &clean
	}
	if input.PuntoReorden != nil && *input.PuntoReorden < 0 {
		return nil, fmt.Errorf("%w: punto_reorden no puede ser negativo", ErrInvalidInput)
	}
	if input.Notas != nil {
		clean := strings.TrimSpace(*input.Notas)
		input.Notas = &clean
	}

	return s.repo.Update(ctx, id, input)
}

func (s *Service) Adjust(ctx context.Context, id int64, delta float64) (*Item, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	if delta == 0 {
		return nil, fmt.Errorf("%w: delta debe ser distinto de 0", ErrInvalidInput)
	}

	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	next := math.Max(0, math.Round((current.Cantidad+delta)*100)/100)
	return s.repo.SetQuantity(ctx, id, next)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func isValidCategory(c string) bool {
	switch c {
	case "lacteos", "reposteria", "frutas", "galletas", "otros":
		return true
	default:
		return false
	}
}
