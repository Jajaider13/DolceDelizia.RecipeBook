package execution

import (
	"context"
	"fmt"
	"math"
	"strings"

	"DolceDelizia.RecipeBook/internal/recipe"
)

type Store interface {
	Create(ctx context.Context, ex Execution) (*Execution, error)
	GetByID(ctx context.Context, id int64) (*Execution, error)
	List(ctx context.Context, params ListParams) ([]Execution, error)
	Finish(ctx context.Context, id int64, estado Status, realYield, variance *float64, notas *string, costSnap *CostSnapshot) (*Execution, error)
}

type RecipeScaler interface {
	Scale(ctx context.Context, id int64, input recipe.ScaleInput) (*recipe.ScaledRecipe, error)
}

type RecipeCostCalculator interface {
	CalculateSnapshot(ctx context.Context, recipeID int64, factor float64) (*CostSnapshot, error)
}

type Service struct {
	repo   Store
	scaler RecipeScaler
	cost   RecipeCostCalculator
}

func NewService(repo Store, scaler RecipeScaler) *Service {
	return &Service{repo: repo, scaler: scaler}
}

func (s *Service) WithCostCalculator(calc RecipeCostCalculator) *Service {
	s.cost = calc
	return s
}

func (s *Service) Start(ctx context.Context, input StartInput) (*Execution, error) {
	scaled, err := s.scaler.Scale(ctx, input.RecetaID, recipe.ScaleInput{
		TargetYield: input.TargetYield,
		Factor:      input.Factor,
	})
	if err != nil {
		return nil, err
	}

	var costSnap *CostSnapshot
	if s.cost != nil {
		if snap, snapErr := s.cost.CalculateSnapshot(ctx, scaled.RecetaID, scaled.Factor); snapErr == nil {
			costSnap = snap
		}
	}

	ex := Execution{
		RecetaID:            scaled.RecetaID,
		Estado:              StatusInProgress,
		Factor:              scaled.Factor,
		RendimientoEsperado: scaled.RendimientoEsperado,
		UnidadRendimiento:   scaled.UnidadRendimiento,
		Notas:               strings.TrimSpace(input.Notas),
		Snapshot:            *scaled,
		CostoSnapshot:       costSnap,
	}

	return s.repo.Create(ctx, ex)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Execution, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, params ListParams) ([]Execution, error) {
	if params.Limit <= 0 || params.Limit > 100 {
		params.Limit = 50
	}
	if params.Offset < 0 {
		params.Offset = 0
	}
	return s.repo.List(ctx, params)
}

func (s *Service) Finish(ctx context.Context, id int64, input FinishInput) (*Execution, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	if input.Estado != StatusCompleted && input.Estado != StatusCancelled {
		return nil, fmt.Errorf("%w: estado debe ser 'completed' o 'cancelled'", ErrInvalidInput)
	}

	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current.Estado != StatusInProgress {
		return nil, ErrInvalidStatus
	}

	var variance *float64
	updatedCost := current.CostoSnapshot
	if input.Estado == StatusCompleted {
		if input.RendimientoReal == nil || *input.RendimientoReal <= 0 {
			return nil, fmt.Errorf("%w: rendimiento_real debe ser mayor a 0 al completar", ErrInvalidInput)
		}
		pct := ((*input.RendimientoReal - current.RendimientoEsperado) / current.RendimientoEsperado) * 100
		rounded := math.Round(pct*100) / 100
		variance = &rounded

		if updatedCost != nil {
			copySnap := *updatedCost
			realUnit := math.Round(copySnap.CostoOperativoTotal / *input.RendimientoReal)
			copySnap.CostoRealPorUnidad = &realUnit
			updatedCost = &copySnap
		}
	}

	if input.Notas != nil {
		clean := strings.TrimSpace(*input.Notas)
		input.Notas = &clean
	}

	return s.repo.Finish(ctx, id, input.Estado, input.RendimientoReal, variance, input.Notas, updatedCost)
}
