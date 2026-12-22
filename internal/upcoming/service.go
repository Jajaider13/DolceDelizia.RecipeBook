package upcoming

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Store interface {
	Create(ctx context.Context, input CreateInput) (*Creation, error)
	GetByID(ctx context.Context, id int64) (*Creation, error)
	List(ctx context.Context, params ListParams) ([]Creation, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*Creation, error)
	Delete(ctx context.Context, id int64) error
}

type Service struct {
	repo Store
}

func NewService(repo Store) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*Creation, error) {
	input.Titulo = strings.TrimSpace(input.Titulo)
	if input.Titulo == "" {
		return nil, fmt.Errorf("%w: el título es obligatorio", ErrInvalidInput)
	}
	input.Descripcion = strings.TrimSpace(input.Descripcion)

	input.FechaObjetivo = strings.TrimSpace(input.FechaObjetivo)
	if input.FechaObjetivo != "" {
		if _, err := time.Parse("2006-01-02", input.FechaObjetivo); err != nil {
			return nil, fmt.Errorf("%w: fecha_objetivo debe tener formato YYYY-MM-DD", ErrInvalidInput)
		}
	}

	estado := Status(strings.ToLower(strings.TrimSpace(string(input.Estado))))
	if estado == "" {
		estado = StatusIdea
	}
	if !isValidStatus(estado) {
		return nil, fmt.Errorf("%w: estado debe ser 'idea', 'planificado', 'en_proceso' o 'completado'", ErrInvalidInput)
	}
	input.Estado = estado

	if input.RecetaID != nil && *input.RecetaID <= 0 {
		return nil, fmt.Errorf("%w: receta_id debe ser mayor a 0", ErrInvalidInput)
	}
	input.Etiquetas = normalizeTags(input.Etiquetas)

	return s.repo.Create(ctx, input)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Creation, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, params ListParams) ([]Creation, error) {
	if params.Limit <= 0 || params.Limit > 200 {
		params.Limit = 100
	}
	if params.Offset < 0 {
		params.Offset = 0
	}
	params.Estado = strings.ToLower(strings.TrimSpace(params.Estado))
	params.Query = strings.TrimSpace(params.Query)
	return s.repo.List(ctx, params)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*Creation, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	if input.Titulo == nil &&
		input.Descripcion == nil &&
		input.FechaObjetivo == nil &&
		input.Estado == nil &&
		input.RecetaID == nil &&
		!input.ClearRecetaID &&
		input.Etiquetas == nil {
		return nil, fmt.Errorf("%w: debes enviar al menos un campo para actualizar", ErrInvalidInput)
	}

	if input.Titulo != nil {
		clean := strings.TrimSpace(*input.Titulo)
		if clean == "" {
			return nil, fmt.Errorf("%w: el título no puede estar vacío", ErrInvalidInput)
		}
		input.Titulo = &clean
	}
	if input.Descripcion != nil {
		clean := strings.TrimSpace(*input.Descripcion)
		input.Descripcion = &clean
	}
	if input.FechaObjetivo != nil {
		clean := strings.TrimSpace(*input.FechaObjetivo)
		if clean != "" {
			if _, err := time.Parse("2006-01-02", clean); err != nil {
				return nil, fmt.Errorf("%w: fecha_objetivo debe tener formato YYYY-MM-DD", ErrInvalidInput)
			}
		}
		input.FechaObjetivo = &clean
	}
	if input.Estado != nil {
		clean := Status(strings.ToLower(strings.TrimSpace(string(*input.Estado))))
		if !isValidStatus(clean) {
			return nil, fmt.Errorf("%w: estado debe ser 'idea', 'planificado', 'en_proceso' o 'completado'", ErrInvalidInput)
		}
		input.Estado = &clean
	}
	if input.RecetaID != nil && *input.RecetaID <= 0 {
		return nil, fmt.Errorf("%w: receta_id debe ser mayor a 0", ErrInvalidInput)
	}
	if input.Etiquetas != nil {
		clean := normalizeTags(*input.Etiquetas)
		input.Etiquetas = &clean
	}

	return s.repo.Update(ctx, id, input)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func isValidStatus(st Status) bool {
	switch st {
	case StatusIdea, StatusPlanificado, StatusEnProceso, StatusCompletado:
		return true
	default:
		return false
	}
}

func normalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, raw := range tags {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		key := strings.ToLower(t)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, t)
	}
	return out
}
