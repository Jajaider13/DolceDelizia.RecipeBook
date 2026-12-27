package ingredient

import (
	"context"
	"fmt"
	"strings"

	"DolceDelizia.RecipeBook/internal/units"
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

	input.UnidadBase = strings.ToLower(strings.TrimSpace(input.UnidadBase))
	if input.UnidadBase == "" {
		input.UnidadBase = "g"
	}
	if !isValidUnit(input.UnidadBase) {
		return nil, fmt.Errorf("%w: unidad_base debe ser 'g', 'ml' o 'ud'", ErrInvalidInput)
	}

	input.Tipo = strings.ToLower(strings.TrimSpace(input.Tipo))
	if input.Tipo == "" {
		input.Tipo = TipoMateriaPrima
	}
	if !isValidTipo(input.Tipo) {
		return nil, fmt.Errorf("%w: tipo debe ser 'materia_prima' o 'empaque'", ErrInvalidInput)
	}

	input.UnidadCompra = strings.ToLower(strings.TrimSpace(input.UnidadCompra))
	input.Proveedor = strings.TrimSpace(input.Proveedor)
	input.PrecioNotas = strings.TrimSpace(input.PrecioNotas)

	if err := validatePricing(
		input.UnidadBase,
		input.PrecioCompra,
		input.CantidadCompra,
		input.UnidadCompra,
		input.MermaPct,
		input.CostoUnitarioEstimado,
	); err != nil {
		return nil, err
	}

	if input.PrecioCompra > 0 && input.UnidadCompra == "" {
		input.UnidadCompra = input.UnidadBase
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

	if input.Nombre == nil &&
		input.UnidadBase == nil &&
		input.Tipo == nil &&
		input.PrecioCompra == nil &&
		input.CantidadCompra == nil &&
		input.UnidadCompra == nil &&
		input.MermaPct == nil &&
		input.CostoUnitarioEstimado == nil &&
		input.Proveedor == nil &&
		input.PrecioNotas == nil {
		return nil, fmt.Errorf("%w: debes enviar al menos un campo para actualizar", ErrInvalidInput)
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Nombre != nil {
		clean := strings.TrimSpace(*input.Nombre)
		if clean == "" {
			return nil, fmt.Errorf("%w: el nombre no puede estar vacío", ErrInvalidInput)
		}
		input.Nombre = &clean
	}

	mergedUnit := existing.UnidadBase
	if input.UnidadBase != nil {
		clean := strings.ToLower(strings.TrimSpace(*input.UnidadBase))
		if !isValidUnit(clean) {
			return nil, fmt.Errorf("%w: unidad_base debe ser 'g', 'ml' o 'ud'", ErrInvalidInput)
		}
		input.UnidadBase = &clean
		mergedUnit = clean
	}

	if input.Tipo != nil {
		clean := strings.ToLower(strings.TrimSpace(*input.Tipo))
		if !isValidTipo(clean) {
			return nil, fmt.Errorf("%w: tipo debe ser 'materia_prima' o 'empaque'", ErrInvalidInput)
		}
		input.Tipo = &clean
	}

	mergedPrecio := existing.PrecioCompra
	if input.PrecioCompra != nil {
		mergedPrecio = *input.PrecioCompra
	}

	mergedCantidad := existing.CantidadCompra
	if input.CantidadCompra != nil {
		mergedCantidad = *input.CantidadCompra
	}

	mergedUnidadCompra := existing.UnidadCompra
	if input.UnidadCompra != nil {
		clean := strings.ToLower(strings.TrimSpace(*input.UnidadCompra))
		input.UnidadCompra = &clean
		mergedUnidadCompra = clean
	}

	mergedMerma := existing.MermaPct
	if input.MermaPct != nil {
		mergedMerma = *input.MermaPct
	}

	mergedEstimado := existing.CostoUnitarioEstimado
	if input.CostoUnitarioEstimado != nil {
		mergedEstimado = *input.CostoUnitarioEstimado
	}

	if input.Proveedor != nil {
		clean := strings.TrimSpace(*input.Proveedor)
		input.Proveedor = &clean
	}

	if input.PrecioNotas != nil {
		clean := strings.TrimSpace(*input.PrecioNotas)
		input.PrecioNotas = &clean
	}

	if err := validatePricing(
		mergedUnit,
		mergedPrecio,
		mergedCantidad,
		mergedUnidadCompra,
		mergedMerma,
		mergedEstimado,
	); err != nil {
		return nil, err
	}

	if mergedPrecio > 0 && mergedUnidadCompra == "" {
		u := mergedUnit
		input.UnidadCompra = &u
	}

	return s.repo.Update(ctx, id, existing, input)
}

func (s *Service) ListPriceHistory(ctx context.Context, id int64, limit int) ([]PriceHistoryEntry, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.repo.ListPriceHistory(ctx, id, limit)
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

func isValidTipo(t string) bool {
	return t == TipoMateriaPrima || t == TipoEmpaque
}

func validatePricing(
	unidadBase string,
	precioCompra, cantidadCompra float64,
	unidadCompra string,
	mermaPct, costoEstimado float64,
) error {
	if precioCompra < 0 {
		return fmt.Errorf("%w: precio_compra no puede ser negativo", ErrInvalidInput)
	}
	if cantidadCompra < 0 {
		return fmt.Errorf("%w: cantidad_compra no puede ser negativa", ErrInvalidInput)
	}
	if mermaPct < 0 || mermaPct >= 100 {
		return fmt.Errorf("%w: merma_pct debe estar entre 0 y 99.9", ErrInvalidInput)
	}
	if costoEstimado < 0 {
		return fmt.Errorf("%w: costo_unitario_estimado no puede ser negativo", ErrInvalidInput)
	}
	if precioCompra > 0 {
		if cantidadCompra <= 0 {
			return fmt.Errorf("%w: cantidad_compra debe ser mayor a 0 cuando precio_compra es mayor a 0", ErrInvalidInput)
		}
		u := unidadCompra
		if u == "" {
			u = unidadBase
		}
		if _, ok := units.Convert(cantidadCompra, u, unidadBase); !ok {
			return fmt.Errorf("%w: unidad_compra '%s' no es compatible con unidad_base '%s'", ErrInvalidInput, u, unidadBase)
		}
	}
	return nil
}
