package finance

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"DolceDelizia.RecipeBook/internal/costing"
	"DolceDelizia.RecipeBook/internal/units"
)

type Service struct {
	repo       *Repository
	costingSvc *costing.Service
}

func NewService(repo *Repository, costingSvc *costing.Service) *Service {
	return &Service{
		repo:       repo,
		costingSvc: costingSvc,
	}
}

func (s *Service) CreateExpense(ctx context.Context, in CreateExpenseInput) (*Expense, error) {
	in.Fecha = strings.TrimSpace(in.Fecha)
	if len(in.Fecha) != 10 {
		return nil, fmt.Errorf("%w: fecha debe tener formato YYYY-MM-DD", ErrInvalidInput)
	}
	if _, err := time.Parse("2006-01-02", in.Fecha); err != nil {
		return nil, fmt.Errorf("%w: fecha inválida", ErrInvalidInput)
	}
	in.Concepto = strings.TrimSpace(in.Concepto)
	if in.Concepto == "" {
		return nil, fmt.Errorf("%w: el concepto es obligatorio", ErrInvalidInput)
	}
	if in.Categoria == "" {
		in.Categoria = CatOtros
	}
	if !isValidCategory(in.Categoria) {
		return nil, fmt.Errorf("%w: categoría de gasto inválida '%s'", ErrInvalidInput, in.Categoria)
	}
	if in.MontoCOP <= 0 {
		return nil, fmt.Errorf("%w: monto_cop debe ser mayor a 0", ErrInvalidInput)
	}
	in.MontoCOP = math.Round(in.MontoCOP)
	in.Notas = strings.TrimSpace(in.Notas)
	return s.repo.CreateExpense(ctx, in)
}

func (s *Service) ListExpenses(ctx context.Context, p ListExpensesParams) ([]Expense, error) {
	if p.Limit <= 0 || p.Limit > 500 {
		p.Limit = 200
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
	p.Month = strings.TrimSpace(p.Month)
	p.Categoria = strings.ToLower(strings.TrimSpace(p.Categoria))
	if p.Categoria != "" && !isValidCategory(ExpenseCategory(p.Categoria)) {
		return nil, fmt.Errorf("%w: categoría inválida '%s'", ErrInvalidInput, p.Categoria)
	}
	return s.repo.ListExpenses(ctx, p)
}

func (s *Service) DeleteExpense(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	return s.repo.DeleteExpense(ctx, id)
}

func (s *Service) MonthlySummary(ctx context.Context, month string) (*MonthlySummary, error) {
	month = strings.TrimSpace(month)
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	baseMonthTime, err := time.Parse("2006-01", month)
	if err != nil {
		return nil, fmt.Errorf("%w: month debe tener formato YYYY-MM", ErrInvalidInput)
	}

	cfg := costing.DefaultZeroConfig()
	if s.costingSvc != nil {
		if loaded, err := s.costingSvc.GetConfig(ctx); err == nil {
			cfg = loaded
		}
	}

	ingresosCobrados, porMetodo, err := s.repo.PaymentsByMethodForMonth(ctx, month)
	if err != nil {
		return nil, err
	}
	ordersAgg, err := s.repo.OrdersForMonth(ctx, month)
	if err != nil {
		return nil, err
	}
	gastosFijos, gastosVariables, gastosPorCat, err := s.repo.ExpensesSummaryForMonth(ctx, month)
	if err != nil {
		return nil, err
	}

	gastosTotales := math.Round(gastosFijos + gastosVariables)
	ingresosCobrados = math.Round(ingresosCobrados)
	ventasTotales := math.Round(ordersAgg.VentasTotales)
	saldoPorCobrar := math.Max(0, math.Round(ventasTotales-ordersAgg.PagadoEnEsos))
	flujoNeto := ingresosCobrados - gastosTotales

	// Punto de equilibrio
	gastosFijosObj := math.Round(gastosFijos)
	fuenteFijos := "registrados"
	if gastosFijosObj <= 0 {
		if cfg.GastosFijosMensuales > 0 {
			gastosFijosObj = math.Round(cfg.GastosFijosMensuales)
			fuenteFijos = "config_costos"
		} else {
			fuenteFijos = "sin_definir"
		}
	}

	margenContrib := 0.0
	if ventasTotales > 0 {
		margenContrib = units.Round2(((ventasTotales - ordersAgg.CostoEstimado) / ventasTotales) * 100.0)
	} else if cfg.MargenGananciaPct+cfg.CrecimientoPct > 0 {
		margenContrib = units.Round2(cfg.MargenGananciaPct + cfg.CrecimientoPct)
	}

	ticketProm := 0.0
	if ordersAgg.CantidadPedidos > 0 {
		ticketProm = math.Round(ventasTotales / float64(ordersAgg.CantidadPedidos))
	}

	ventasEq := 0.0
	pedidosEq := 0
	progresoPct := 0.0
	faltanteEq := 0.0
	alcanzado := false
	if gastosFijosObj > 0 && margenContrib > 0 {
		ventasEq = math.Ceil(gastosFijosObj / (margenContrib / 100.0))
		if ticketProm > 0 {
			pedidosEq = int(math.Ceil(ventasEq / ticketProm))
		}
		progresoPct = units.Round2(math.Min(100, (ventasTotales/ventasEq)*100.0))
		faltanteEq = math.Max(0, math.Round(ventasEq-ventasTotales))
		alcanzado = ventasTotales >= ventasEq
	}

	// Fondo de crecimiento acumulado
	histPayments, err := s.repo.TotalHistoricalPayments(ctx)
	if err != nil {
		return nil, err
	}
	equipSpent, err := s.repo.TotalEquipmentExpenses(ctx)
	if err != nil {
		return nil, err
	}
	aportadoMes := math.Round(ingresosCobrados * (cfg.CrecimientoPct / 100.0))
	aportadoTotal := math.Round(histPayments * (cfg.CrecimientoPct / 100.0))
	equipSpent = math.Round(equipSpent)
	disponible := aportadoTotal - equipSpent

	// Tendencia 6 meses terminando en `month`
	trend := make([]MonthlyTrendPoint, 0, 6)
	for offset := -5; offset <= 0; offset++ {
		m := baseMonthTime.AddDate(0, offset, 0).Format("2006-01")
		inc, _, err := s.repo.PaymentsByMethodForMonth(ctx, m)
		if err != nil {
			return nil, err
		}
		gf, gv, _, err := s.repo.ExpensesSummaryForMonth(ctx, m)
		if err != nil {
			return nil, err
		}
		incR := math.Round(inc)
		expR := math.Round(gf + gv)
		trend = append(trend, MonthlyTrendPoint{
			Month:               m,
			IngresosCobradosCOP: incR,
			GastosCOP:           expR,
			FlujoNetoCOP:        incR - expR,
		})
	}

	return &MonthlySummary{
		Month:                      month,
		Moneda:                     "COP",
		IngresosCobradosCOP:        ingresosCobrados,
		PorMetodo:                  porMetodo,
		VentasTotalesCOP:           ventasTotales,
		CantidadPedidos:            ordersAgg.CantidadPedidos,
		PedidosEntregados:          ordersAgg.Entregados,
		SaldoPorCobrarMesCOP:       saldoPorCobrar,
		CostoEstimadoPedidosCOP:    math.Round(ordersAgg.CostoEstimado),
		GananciaEstimadaPedidosCOP: math.Round(ordersAgg.GananciaEstimada),
		GastosFijosCOP:             math.Round(gastosFijos),
		GastosVariablesCOP:         math.Round(gastosVariables),
		GastosTotalesCOP:           gastosTotales,
		GastosPorCategoria:         gastosPorCat,
		FlujoNetoCajaCOP:           flujoNeto,
		PuntoEquilibrio: BreakEvenSummary{
			GastosFijosObjetivoCOP: gastosFijosObj,
			FuenteGastosFijos:      fuenteFijos,
			MargenContribucionPct:  margenContrib,
			TicketPromedioCOP:      ticketProm,
			VentasEquilibrioCOP:    ventasEq,
			PedidosEquilibrio:      pedidosEq,
			ProgresoPct:            progresoPct,
			FaltanteCOP:            faltanteEq,
			Alcanzado:              alcanzado,
		},
		FondoCrecimiento: GrowthFundSummary{
			CrecimientoPct:           cfg.CrecimientoPct,
			AportadoMesCOP:           aportadoMes,
			AportadoTotalCOP:         aportadoTotal,
			InvertidoEquiposTotalCOP: equipSpent,
			DisponibleEstimadoCOP:    disponible,
		},
		Tendencia6M: trend,
	}, nil
}

func isValidCategory(c ExpenseCategory) bool {
	switch c {
	case CatInsumos, CatEmpaques, CatServicios, CatPublicidad, CatEquipos, CatOtros:
		return true
	default:
		return false
	}
}
