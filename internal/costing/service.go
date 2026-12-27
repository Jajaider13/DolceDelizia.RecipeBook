package costing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/recipe"
	"DolceDelizia.RecipeBook/internal/units"
)

type Service struct {
	repo          *Repository
	recipeSvc     *recipe.Service
	ingredientSvc *ingredient.Service
}

func NewService(repo *Repository, recipeSvc *recipe.Service, ingredientSvc *ingredient.Service) *Service {
	return &Service{
		repo:          repo,
		recipeSvc:     recipeSvc,
		ingredientSvc: ingredientSvc,
	}
}

func (s *Service) GetConfig(ctx context.Context) (Config, error) {
	return s.repo.GetConfig(ctx)
}

func (s *Service) SaveConfig(ctx context.Context, cfg Config) (Config, error) {
	cfg.Moneda = "COP"
	cfg.ModoServicios = strings.ToLower(strings.TrimSpace(cfg.ModoServicios))
	if cfg.ModoServicios == "" {
		cfg.ModoServicios = ModoServiciosPorcentaje
	}
	if cfg.ModoServicios != ModoServiciosPorcentaje && cfg.ModoServicios != ModoServiciosDetallado {
		return Config{}, fmt.Errorf("%w: modo_servicios debe ser 'porcentaje' o 'detallado'", ErrInvalidInput)
	}
	if !isValidRounding(cfg.RedondeoCOP) {
		return Config{}, fmt.Errorf("%w: redondeo_cop debe ser 0, 100, 500 o 1000", ErrInvalidInput)
	}
	if cfg.TarifaHoraTrabajo < 0 ||
		cfg.ServiciosPct < 0 ||
		cfg.CostoHoraHorno < 0 ||
		cfg.GastosFijosMensuales < 0 ||
		cfg.HorasProductivasMes < 0 ||
		cfg.MermaCocinaPct < 0 ||
		cfg.CrecimientoPct < 0 ||
		cfg.MargenGananciaPct < 0 ||
		cfg.MargenMinimoAlertaPct < 0 ||
		cfg.ComisionPct < 0 {
		return Config{}, fmt.Errorf("%w: ningún valor de configuración puede ser negativo", ErrInvalidInput)
	}
	if cfg.CrecimientoPct+cfg.MargenGananciaPct+cfg.ComisionPct >= 95 {
		return Config{}, ErrInvalidMargins
	}

	cfg.Configurado = true
	return s.repo.SaveConfig(ctx, cfg)
}

func (s *Service) CalculateRecipe(ctx context.Context, recipeID int64, input CalculateInput) (*CostResult, error) {
	if recipeID <= 0 {
		return nil, fmt.Errorf("%w: id de receta inválido", ErrInvalidInput)
	}

	cfg, err := s.repo.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	rec, err := s.recipeSvc.GetByID(ctx, recipeID)
	if err != nil {
		if errors.Is(err, recipe.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	ingList, err := s.ingredientSvc.List(ctx, ingredient.PaginateParams{Limit: 500, Offset: 0})
	if err != nil {
		return nil, err
	}
	ingMap := make(map[int64]ingredient.Ingredient, len(ingList))
	for _, item := range ingList {
		ingMap[int64(item.ID)] = item
	}

	return s.calculateWithLoaded(ctx, cfg, rec, ingMap, input)
}

func (s *Service) CalculateModular(ctx context.Context, in ModularCalculateInput) (*ModularCostResult, error) {
	if len(in.Componentes) == 0 {
		return nil, fmt.Errorf("%w: debes seleccionar al menos una capa o receta", ErrInvalidInput)
	}
	if in.TiempoArmadoExtraMin < 0 {
		return nil, fmt.Errorf("%w: tiempo_armado_extra_min no puede ser negativo", ErrInvalidInput)
	}
	globalFactor := 1.0
	if in.FactorGlobal != nil {
		if *in.FactorGlobal <= 0 {
			return nil, fmt.Errorf("%w: factor_global debe ser mayor a 0", ErrInvalidInput)
		}
		globalFactor = *in.FactorGlobal
	}

	cfg, err := s.repo.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	params, err := resolveParams(cfg, &recipe.Recipe{}, CalculateInput{
		MargenGananciaPct: in.MargenGananciaPct,
		CrecimientoPct:    in.CrecimientoPct,
		ComisionPct:       in.ComisionPct,
		MermaCocinaPct:    in.MermaCocinaPct,
		ServiciosPct:      in.ServiciosPct,
		ModoServicios:     in.ModoServicios,
		TarifaHoraTrabajo: in.TarifaHoraTrabajo,
		RedondeoCOP:       in.RedondeoCOP,
	})
	if err != nil {
		return nil, err
	}

	ingList, err := s.ingredientSvc.List(ctx, ingredient.PaginateParams{Limit: 500, Offset: 0})
	if err != nil {
		return nil, err
	}
	ingMap := make(map[int64]ingredient.Ingredient, len(ingList))
	for _, item := range ingList {
		ingMap[int64(item.ID)] = item
	}

	type qtyAcc struct {
		ingID int64
		qty   float64
		unit  string
	}
	consolidatedMap := make(map[int64]*qtyAcc)
	compSummaries := make([]ModularComponentSummary, 0, len(in.Componentes))
	extraLines := make([]ExtraCostLine, 0)
	extrasRaw := 0.0
	usaEstimados := false
	activeMinTotal := in.TiempoArmadoExtraMin
	ovenMinTotal := 0.0

	for idx, comp := range in.Componentes {
		if comp.RecetaID <= 0 {
			return nil, fmt.Errorf("%w: receta_id inválido en capa #%d", ErrInvalidInput, idx+1)
		}
		rec, err := s.recipeSvc.GetByID(ctx, comp.RecetaID)
		if err != nil {
			if errors.Is(err, recipe.ErrNotFound) {
				return nil, ErrNotFound
			}
			return nil, err
		}

		compFactor := globalFactor
		if comp.TargetYield != nil && *comp.TargetYield > 0 {
			compFactor = (*comp.TargetYield / rec.RendimientoBase) * globalFactor
		} else if comp.Factor != nil && *comp.Factor > 0 {
			compFactor = (*comp.Factor) * globalFactor
		}

		scaled, err := s.recipeSvc.Scale(ctx, rec.ID, recipe.ScaleInput{Factor: &compFactor})
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}

		compMP := 0.0
		for _, cons := range scaled.IngredientesConsolidados {
			ing, hasIng := ingMap[cons.IngredienteID]
			targetUnit := cons.Unidad
			qtyToAdd := cons.CantidadTotal
			if hasIng {
				targetUnit = ing.UnidadBase
				if conv, ok := units.Convert(cons.CantidadTotal, cons.Unidad, ing.UnidadBase); ok {
					qtyToAdd = conv
					if ing.TienePrecio {
						compMP += conv * ing.CostoPorUnidadBase
					}
				}
			}

			if acc, exists := consolidatedMap[cons.IngredienteID]; exists {
				if conv, ok := units.Convert(qtyToAdd, targetUnit, acc.unit); ok {
					acc.qty += conv
				} else {
					acc.qty += qtyToAdd
				}
			} else {
				consolidatedMap[cons.IngredienteID] = &qtyAcc{
					ingID: cons.IngredienteID,
					qty:   qtyToAdd,
					unit:  targetUnit,
				}
			}
		}

		for _, ex := range rec.CostosExtra {
			applied := ex.Monto
			if ex.EsEscalable {
				applied = ex.Monto * scaled.Factor
			}
			if ex.EsEstimado {
				usaEstimados = true
			}
			extrasRaw += applied
			extraLines = append(extraLines, ExtraCostLine{
				Origen:           "receta",
				Nombre:           fmt.Sprintf("%s (%s)", ex.Nombre, rec.Nombre),
				Categoria:        ex.Categoria,
				MontoBase:        ex.Monto,
				MontoAplicadoCOP: roundCOP(applied),
				EsEscalable:      ex.EsEscalable,
				EsEstimado:       ex.EsEstimado,
				Notas:            ex.Notas,
			})
		}

		activeMinTotal += scaled.TiempoActivoTotalMin
		ovenMinTotal += scaled.TiempoHornoTotalMin

		rol := strings.TrimSpace(comp.Rol)
		if rol == "" {
			rol = fmt.Sprintf("Capa %d", idx+1)
		}
		compSummaries = append(compSummaries, ModularComponentSummary{
			Rol:                  rol,
			RecetaID:             rec.ID,
			Nombre:               rec.Nombre,
			FactorAplicado:       scaled.Factor,
			RendimientoEsperado:  scaled.RendimientoEsperado,
			UnidadRendimiento:    scaled.UnidadRendimiento,
			CostoMateriaPrimaCOP: roundCOP(compMP),
			TiempoActivoMin:      scaled.TiempoActivoTotalMin,
			TiempoHornoMin:       scaled.TiempoHornoTotalMin,
		})
	}

	// Extras puntuales
	for _, ex := range in.ExtrasPuntuales {
		name := strings.TrimSpace(ex.Nombre)
		if name == "" && ex.Monto == 0 {
			continue
		}
		if ex.Monto < 0 {
			return nil, fmt.Errorf("%w: el monto de un costo extra no puede ser negativo", ErrInvalidInput)
		}
		cat := strings.ToLower(strings.TrimSpace(ex.Categoria))
		if cat == "" {
			cat = "otro"
		}
		applied := ex.Monto
		if ex.EsEscalable {
			applied = ex.Monto * globalFactor
		}
		if ex.EsEstimado {
			usaEstimados = true
		}
		extrasRaw += applied
		extraLines = append(extraLines, ExtraCostLine{
			Origen:           "puntual",
			Nombre:           name,
			Categoria:        cat,
			MontoBase:        ex.Monto,
			MontoAplicadoCOP: roundCOP(applied),
			EsEscalable:      ex.EsEscalable,
			EsEstimado:       ex.EsEstimado,
			Notas:            strings.TrimSpace(ex.Notas),
		})
	}

	// Evaluar ingredientes consolidados ordenados por ID
	sortedIDs := make([]int64, 0, len(consolidatedMap))
	for id := range consolidatedMap {
		sortedIDs = append(sortedIDs, id)
	}
	sort.Slice(sortedIDs, func(i, j int) bool { return sortedIDs[i] < sortedIDs[j] })

	ingLines := make([]IngredientCostLine, 0, len(sortedIDs))
	missingPrices := make([]MissingIngredientPrice, 0)
	materiaPrimaRaw := 0.0
	costoIncompleto := false

	for _, id := range sortedIDs {
		acc := consolidatedMap[id]
		ing, ok := ingMap[id]
		if !ok {
			costoIncompleto = true
			missingPrices = append(missingPrices, MissingIngredientPrice{
				IngredienteID: id,
				Nombre:        fmt.Sprintf("Ingrediente #%d", id),
				UnidadBase:    acc.unit,
				Motivo:        "Ingrediente no encontrado en el catálogo",
			})
			continue
		}
		qtyRounded := units.Round2(acc.qty)
		line := IngredientCostLine{
			IngredienteID:     id,
			Nombre:            ing.Nombre,
			Tipo:              ing.Tipo,
			Cantidad:          qtyRounded,
			Unidad:            acc.unit,
			CostoUnitarioBase: ing.CostoPorUnidadBase,
			UnidadBase:        ing.UnidadBase,
			TienePrecio:       ing.TienePrecio,
			EsEstimado:        ing.PrecioEsEstimado,
		}
		if !ing.TienePrecio {
			costoIncompleto = true
			missingPrices = append(missingPrices, MissingIngredientPrice{
				IngredienteID: id,
				Nombre:        ing.Nombre,
				UnidadBase:    ing.UnidadBase,
				Motivo:        "Sin precio configurado",
			})
		} else if qtyBase, convOK := units.Convert(acc.qty, acc.unit, ing.UnidadBase); !convOK {
			line.ErrorUnidad = true
			costoIncompleto = true
			missingPrices = append(missingPrices, MissingIngredientPrice{
				IngredienteID: id,
				Nombre:        ing.Nombre,
				UnidadBase:    ing.UnidadBase,
				Motivo:        fmt.Sprintf("Unidad '%s' incompatible con '%s'", acc.unit, ing.UnidadBase),
			})
		} else {
			sub := qtyBase * ing.CostoPorUnidadBase
			line.SubtotalCOP = roundCOP(sub)
			materiaPrimaRaw += sub
			if ing.PrecioEsEstimado {
				usaEstimados = true
			}
		}
		ingLines = append(ingLines, line)
	}

	costoMateriaPrima := roundCOP(materiaPrimaRaw)
	costoExtras := roundCOP(extrasRaw)
	costoBruto := costoMateriaPrima + costoExtras
	costoMerma := roundCOP(materiaPrimaRaw * (params.MermaCocinaPct / 100.0))
	costoManoObra := roundCOP((activeMinTotal / 60.0) * params.TarifaHoraTrabajo)

	var costoServicios float64
	var serviciosExp string
	if params.ModoServicios == ModoServiciosDetallado {
		hornoCost := (ovenMinTotal / 60.0) * params.CostoHoraHorno
		fijoCost := 0.0
		if params.HorasProductivasMes > 0 {
			fijoCost = (activeMinTotal / 60.0) * (params.GastosFijosMensuales / params.HorasProductivasMes)
		}
		costoServicios = roundCOP(hornoCost + fijoCost)
		serviciosExp = fmt.Sprintf("%.0f min horno + prorrateo gastos fijos", ovenMinTotal)
	} else {
		costoServicios = roundCOP(materiaPrimaRaw * (params.ServiciosPct / 100.0))
		serviciosExp = fmt.Sprintf("%.1f%% sobre materia prima", params.ServiciosPct)
	}

	cot := costoMateriaPrima + costoExtras + costoMerma + costoManoObra + costoServicios
	sumSalePct := (params.CrecimientoPct + params.MargenGananciaPct + params.ComisionPct) / 100.0
	precioBase := 0.0
	if cot > 0 {
		precioBase = cot / (1.0 - sumSalePct)
	}
	precioSugerido := applyRoundingCOP(precioBase, params.RedondeoCOP)
	fondoCrecimiento := roundCOP(precioSugerido * (params.CrecimientoPct / 100.0))
	comision := roundCOP(precioSugerido * (params.ComisionPct / 100.0))
	gananciaSugerida := precioSugerido - cot - fondoCrecimiento - comision
	margenEfectivoPct := 0.0
	if precioSugerido > 0 {
		margenEfectivoPct = units.Round2((gananciaSugerida / precioSugerido) * 100.0)
	}

	yield := in.RendimientoObjetivo
	if yield <= 0 {
		yield = 1
	}
	yieldUnit := strings.TrimSpace(in.UnidadRendimiento)
	if yieldUnit == "" {
		yieldUnit = "porciones"
	}
	nombre := strings.TrimSpace(in.Nombre)
	if nombre == "" {
		nombre = "Torta Personalizada"
	}

	estadoSugerido := evaluateMarginStatus(costoIncompleto, usaEstimados, margenEfectivoPct, params.MargenGananciaPct, params.MargenMinimoAlertaPct)
	desgloseSugerido := buildBreakdown(
		precioSugerido,
		costoMateriaPrima, false,
		costoExtras, len(extraLines),
		costoMerma, params.MermaCocinaPct,
		costoManoObra, activeMinTotal, params.TarifaHoraTrabajo, true,
		costoServicios, serviciosExp,
		fondoCrecimiento, params.CrecimientoPct,
		comision, params.ComisionPct,
		gananciaSugerida, estadoSugerido,
	)

	var fixedEval *FixedPriceEval
	estadoFinal := estadoSugerido
	if in.PrecioVentaSimulado != nil && *in.PrecioVentaSimulado > 0 {
		targetPrice := roundCOP(*in.PrecioVentaSimulado)
		crecFij := roundCOP(targetPrice * (params.CrecimientoPct / 100.0))
		comFij := roundCOP(targetPrice * (params.ComisionPct / 100.0))
		ganReal := targetPrice - cot - crecFij - comFij
		margenReal := units.Round2((ganReal / targetPrice) * 100.0)
		estFij := evaluateMarginStatus(costoIncompleto, usaEstimados, margenReal, params.MargenGananciaPct, params.MargenMinimoAlertaPct)
		fixedEval = &FixedPriceEval{
			PrecioFijado:          targetPrice,
			PrecioPorUnidad:       roundCOP(targetPrice / yield),
			DiferenciaVsSugerido:  targetPrice - precioSugerido,
			FondoCrecimientoCOP:   crecFij,
			ComisionCOP:           comFij,
			GananciaRealCOP:       ganReal,
			GananciaRealPorUnidad: roundCOP(ganReal / yield),
			MargenRealPct:         margenReal,
			EstadoMargen:          estFij,
			EsSimulado:            true,
			Desglose: buildBreakdown(
				targetPrice,
				costoMateriaPrima, false,
				costoExtras, len(extraLines),
				costoMerma, params.MermaCocinaPct,
				costoManoObra, activeMinTotal, params.TarifaHoraTrabajo, true,
				costoServicios, serviciosExp,
				crecFij, params.CrecimientoPct,
				comFij, params.ComisionPct,
				ganReal, estFij,
			),
		}
		estadoFinal = estFij
	}

	var alertas []string
	if !cfg.Configurado {
		alertas = append(alertas, "Aún no has configurado tus tarifas y márgenes globales en Costos.")
	}
	if costoIncompleto {
		alertas = append(alertas, fmt.Sprintf("Faltan precios en %d ingrediente(s) de las capas seleccionadas.", len(missingPrices)))
	}

	return &ModularCostResult{
		CostResult: CostResult{
			RecetaID:                  0,
			Nombre:                    nombre,
			Factor:                    units.Round2(globalFactor),
			RendimientoEsperado:       units.Round2(yield),
			UnidadRendimiento:         yieldUnit,
			Moneda:                    "COP",
			Configurado:               cfg.Configurado,
			CostoIncompleto:           costoIncompleto,
			UsaEstimados:              usaEstimados,
			IngredientesSinPrecio:     missingPrices,
			Alertas:                   alertas,
			Ingredientes:              ingLines,
			Extras:                    extraLines,
			TiempoActivoMin:           units.Round2(activeMinTotal),
			TiempoHornoMin:            units.Round2(ovenMinTotal),
			TiempoIncluyeSubrecetas:   true,
			ParametrosAplicados:       params,
			CostoMateriaPrima:         costoMateriaPrima,
			CostoExtras:               costoExtras,
			CostoBruto:                costoBruto,
			CostoBrutoPorUnidad:       roundCOP(costoBruto / yield),
			CostoMermaCocina:          costoMerma,
			CostoManoObra:             costoManoObra,
			CostoServicios:            costoServicios,
			CostoOperativoTotal:       cot,
			CostoPorUnidad:            roundCOP(cot / yield),
			PrecioBaseSinRedondeo:     units.Round2(precioBase),
			PrecioSugerido:            precioSugerido,
			PrecioSugeridoPorUnidad:   roundCOP(precioSugerido / yield),
			AjusteRedondeo:            units.Round2(precioSugerido - precioBase),
			FondoCrecimientoCOP:       fondoCrecimiento,
			ComisionCOP:               comision,
			GananciaSugeridaCOP:       gananciaSugerida,
			GananciaSugeridaPorUnidad: roundCOP(gananciaSugerida / yield),
			MargenGananciaEfectivoPct: margenEfectivoPct,
			DesglosePrecioSugerido:    desgloseSugerido,
			PrecioFijadoEval:          fixedEval,
			EstadoMargen:              estadoFinal,
		},
		Componentes:          compSummaries,
		TiempoArmadoExtraMin: in.TiempoArmadoExtraMin,
	}, nil
}

func (s *Service) Overview(ctx context.Context) (*OverviewResponse, error) {
	cfg, err := s.repo.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	ingList, err := s.ingredientSvc.List(ctx, ingredient.PaginateParams{Limit: 500, Offset: 0})
	if err != nil {
		return nil, err
	}
	ingMap := make(map[int64]ingredient.Ingredient, len(ingList))
	missingIngCount := 0
	for _, item := range ingList {
		ingMap[int64(item.ID)] = item
		if !item.TienePrecio {
			missingIngCount++
		}
	}

	recipes, err := s.recipeSvc.List(ctx, recipe.PaginateParams{Limit: 200, Offset: 0})
	if err != nil {
		return nil, err
	}

	summaries := make([]RecipeCostSummary, 0, len(recipes))
	var stats OverviewStats
	stats.TotalRecetas = len(recipes)
	stats.IngredientesSinPrecioCount = missingIngCount

	marginSum := 0.0
	marginCount := 0

	for _, r := range recipes {
		fullRec, err := s.recipeSvc.GetByID(ctx, r.ID)
		if err != nil {
			continue
		}
		res, err := s.calculateWithLoaded(ctx, cfg, fullRec, ingMap, CalculateInput{})
		if err != nil {
			continue
		}

		ganancia := res.GananciaSugeridaCOP
		margen := res.MargenGananciaEfectivoPct
		var precioFijado *float64
		if res.PrecioFijadoEval != nil {
			p := res.PrecioFijadoEval.PrecioFijado
			precioFijado = &p
			ganancia = res.PrecioFijadoEval.GananciaRealCOP
			margen = res.PrecioFijadoEval.MargenRealPct
		}

		tieneOverrides := fullRec.MargenGananciaPct != nil ||
			fullRec.CrecimientoPct != nil ||
			fullRec.ComisionPct != nil ||
			fullRec.MermaCocinaPct != nil ||
			fullRec.ServiciosPct != nil

		if res.CostoIncompleto {
			stats.RecetasIncompletas++
		} else {
			stats.RecetasCosteadas++
			marginSum += margen
			marginCount++
		}
		if res.EstadoMargen == EstadoAlerta || res.EstadoMargen == EstadoPerdida {
			stats.RecetasEnAlerta++
		}

		summaries = append(summaries, RecipeCostSummary{
			RecetaID:                   fullRec.ID,
			Nombre:                     fullRec.Nombre,
			Clasificacion:              fullRec.Clasificacion,
			RendimientoBase:            fullRec.RendimientoBase,
			UnidadRendimiento:          fullRec.UnidadRendimiento,
			CostoBruto:                 res.CostoBruto,
			CostoOperativoTotal:        res.CostoOperativoTotal,
			PrecioSugerido:             res.PrecioSugerido,
			PrecioFijado:               precioFijado,
			GananciaCOP:                ganancia,
			MargenPct:                  margen,
			EstadoMargen:               res.EstadoMargen,
			CostoIncompleto:            res.CostoIncompleto,
			UsaEstimados:               res.UsaEstimados,
			IngredientesSinPrecioCount: len(res.IngredientesSinPrecio),
			TieneOverrides:             tieneOverrides,
		})
	}

	if marginCount > 0 {
		stats.MargenPromedioPct = units.Round2(marginSum / float64(marginCount))
	}

	return &OverviewResponse{
		Configurado: cfg.Configurado,
		Config:      cfg,
		Resumen:     stats,
		Recetas:     summaries,
	}, nil
}

func (s *Service) calculateWithLoaded(
	ctx context.Context,
	cfg Config,
	rec *recipe.Recipe,
	ingMap map[int64]ingredient.Ingredient,
	input CalculateInput,
) (*CostResult, error) {
	scaleIn := recipe.ScaleInput{
		TargetYield: input.TargetYield,
		Factor:      input.Factor,
	}
	if scaleIn.TargetYield == nil && scaleIn.Factor == nil {
		one := 1.0
		scaleIn.Factor = &one
	}

	scaled, err := s.recipeSvc.Scale(ctx, rec.ID, scaleIn)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	params, err := resolveParams(cfg, rec, input)
	if err != nil {
		return nil, err
	}

	// 1. Materia prima desde ingredientes consolidados
	ingLines := make([]IngredientCostLine, 0, len(scaled.IngredientesConsolidados))
	missingPrices := make([]MissingIngredientPrice, 0)
	materiaPrimaRaw := 0.0
	costoIncompleto := false
	usaEstimados := false

	for _, cons := range scaled.IngredientesConsolidados {
		ing, ok := ingMap[cons.IngredienteID]
		if !ok {
			costoIncompleto = true
			missingPrices = append(missingPrices, MissingIngredientPrice{
				IngredienteID: cons.IngredienteID,
				Nombre:        fmt.Sprintf("Ingrediente #%d", cons.IngredienteID),
				UnidadBase:    cons.Unidad,
				Motivo:        "Ingrediente no encontrado en el catálogo",
			})
			continue
		}

		line := IngredientCostLine{
			IngredienteID:     cons.IngredienteID,
			Nombre:            ing.Nombre,
			Tipo:              ing.Tipo,
			Cantidad:          cons.CantidadTotal,
			Unidad:            cons.Unidad,
			CostoUnitarioBase: ing.CostoPorUnidadBase,
			UnidadBase:        ing.UnidadBase,
			TienePrecio:       ing.TienePrecio,
			EsEstimado:        ing.PrecioEsEstimado,
		}

		if !ing.TienePrecio {
			costoIncompleto = true
			missingPrices = append(missingPrices, MissingIngredientPrice{
				IngredienteID: cons.IngredienteID,
				Nombre:        ing.Nombre,
				UnidadBase:    ing.UnidadBase,
				Motivo:        "Sin precio configurado",
			})
		} else {
			qtyInBase, convOK := units.Convert(cons.CantidadTotal, cons.Unidad, ing.UnidadBase)
			if !convOK {
				line.ErrorUnidad = true
				costoIncompleto = true
				missingPrices = append(missingPrices, MissingIngredientPrice{
					IngredienteID: cons.IngredienteID,
					Nombre:        ing.Nombre,
					UnidadBase:    ing.UnidadBase,
					Motivo:        fmt.Sprintf("Unidad '%s' incompatible con '%s'", cons.Unidad, ing.UnidadBase),
				})
			} else {
				sub := qtyInBase * ing.CostoPorUnidadBase
				line.SubtotalCOP = roundCOP(sub)
				materiaPrimaRaw += sub
				if ing.PrecioEsEstimado {
					usaEstimados = true
				}
			}
		}

		ingLines = append(ingLines, line)
	}

	// Costo estimado rápido de la receta (nivel 3)
	usaCostoEstimadoReceta := false
	if input.CostoEstimadoRecetaOverride != nil && *input.CostoEstimadoRecetaOverride > 0 {
		materiaPrimaRaw = *input.CostoEstimadoRecetaOverride * scaled.Factor
		usaEstimados = true
		usaCostoEstimadoReceta = true
		costoIncompleto = false
	} else if rec.CostoEstimadoRapido != nil && *rec.CostoEstimadoRapido > 0 {
		useQuick := false
		if input.UsarCostoEstimadoReceta != nil {
			useQuick = *input.UsarCostoEstimadoReceta
		} else if costoIncompleto || len(scaled.IngredientesConsolidados) == 0 {
			useQuick = true
		}
		if useQuick {
			materiaPrimaRaw = *rec.CostoEstimadoRapido * scaled.Factor
			usaEstimados = true
			usaCostoEstimadoReceta = true
			costoIncompleto = false
		}
	}

	// 2. Extras guardados en la receta + puntuales del cotizador
	extraLines := make([]ExtraCostLine, 0, len(rec.CostosExtra)+len(input.ExtrasPuntuales))
	extrasRaw := 0.0

	for _, ex := range rec.CostosExtra {
		applied := ex.Monto
		if ex.EsEscalable {
			applied = ex.Monto * scaled.Factor
		}
		if ex.EsEstimado {
			usaEstimados = true
		}
		extrasRaw += applied
		extraLines = append(extraLines, ExtraCostLine{
			Origen:           "receta",
			Nombre:           ex.Nombre,
			Categoria:        ex.Categoria,
			MontoBase:        ex.Monto,
			MontoAplicadoCOP: roundCOP(applied),
			EsEscalable:      ex.EsEscalable,
			EsEstimado:       ex.EsEstimado,
			Notas:            ex.Notas,
		})
	}

	for _, ex := range input.ExtrasPuntuales {
		name := strings.TrimSpace(ex.Nombre)
		if name == "" && ex.Monto == 0 {
			continue
		}
		if ex.Monto < 0 {
			return nil, fmt.Errorf("%w: el monto de un costo extra no puede ser negativo", ErrInvalidInput)
		}
		cat := strings.ToLower(strings.TrimSpace(ex.Categoria))
		if cat == "" {
			cat = "otro"
		}
		applied := ex.Monto
		if ex.EsEscalable {
			applied = ex.Monto * scaled.Factor
		}
		if ex.EsEstimado {
			usaEstimados = true
		}
		extrasRaw += applied
		extraLines = append(extraLines, ExtraCostLine{
			Origen:           "puntual",
			Nombre:           name,
			Categoria:        cat,
			MontoBase:        ex.Monto,
			MontoAplicadoCOP: roundCOP(applied),
			EsEscalable:      ex.EsEscalable,
			EsEstimado:       ex.EsEstimado,
			Notas:            strings.TrimSpace(ex.Notas),
		})
	}

	// 3. Tiempos
	activeMin := scaled.TiempoActivoTotalMin
	ovenMin := scaled.TiempoHornoTotalMin
	fromSubs := scaled.TiemposDesdeSubrecetas
	if input.TiempoActivoMin != nil {
		if *input.TiempoActivoMin < 0 {
			return nil, fmt.Errorf("%w: tiempo_activo_min no puede ser negativo", ErrInvalidInput)
		}
		activeMin = *input.TiempoActivoMin
		fromSubs = false
	}
	if input.TiempoHornoMin != nil {
		if *input.TiempoHornoMin < 0 {
			return nil, fmt.Errorf("%w: tiempo_horno_min no puede ser negativo", ErrInvalidInput)
		}
		ovenMin = *input.TiempoHornoMin
		fromSubs = false
	}

	// 4. Costos operativos
	costoMateriaPrima := roundCOP(materiaPrimaRaw)
	costoExtras := roundCOP(extrasRaw)
	costoBruto := costoMateriaPrima + costoExtras
	costoMerma := roundCOP(materiaPrimaRaw * (params.MermaCocinaPct / 100.0))
	costoManoObra := roundCOP((activeMin / 60.0) * params.TarifaHoraTrabajo)

	var costoServicios float64
	var serviciosExplicacion string
	if params.ModoServicios == ModoServiciosDetallado {
		hornoCost := (ovenMin / 60.0) * params.CostoHoraHorno
		fijoCost := 0.0
		if params.HorasProductivasMes > 0 {
			fijoCost = (activeMin / 60.0) * (params.GastosFijosMensuales / params.HorasProductivasMes)
		}
		costoServicios = roundCOP(hornoCost + fijoCost)
		serviciosExplicacion = fmt.Sprintf("%.0f min horno + prorrateo gastos fijos", ovenMin)
	} else {
		costoServicios = roundCOP(materiaPrimaRaw * (params.ServiciosPct / 100.0))
		serviciosExplicacion = fmt.Sprintf("%.1f%% sobre materia prima", params.ServiciosPct)
	}

	cot := costoMateriaPrima + costoExtras + costoMerma + costoManoObra + costoServicios

	// 5. Precio sugerido con Margen Real sobre precio de venta
	sumSalePct := (params.CrecimientoPct + params.MargenGananciaPct + params.ComisionPct) / 100.0
	precioBase := 0.0
	if cot > 0 {
		precioBase = cot / (1.0 - sumSalePct)
	}
	precioSugerido := applyRoundingCOP(precioBase, params.RedondeoCOP)
	ajusteRedondeo := units.Round2(precioSugerido - precioBase)

	fondoCrecimiento := roundCOP(precioSugerido * (params.CrecimientoPct / 100.0))
	comision := roundCOP(precioSugerido * (params.ComisionPct / 100.0))
	gananciaSugerida := precioSugerido - cot - fondoCrecimiento - comision

	margenEfectivoPct := 0.0
	if precioSugerido > 0 {
		margenEfectivoPct = units.Round2((gananciaSugerida / precioSugerido) * 100.0)
	}

	yield := scaled.RendimientoEsperado
	costoPorUnidad := 0.0
	costoBrutoPorUnidad := 0.0
	precioSugeridoPorUnidad := 0.0
	gananciaSugeridaPorUnidad := 0.0
	if yield > 0 {
		costoPorUnidad = roundCOP(cot / yield)
		costoBrutoPorUnidad = roundCOP(costoBruto / yield)
		precioSugeridoPorUnidad = roundCOP(precioSugerido / yield)
		gananciaSugeridaPorUnidad = roundCOP(gananciaSugerida / yield)
	}

	estadoSugerido := evaluateMarginStatus(costoIncompleto, usaEstimados, margenEfectivoPct, params.MargenGananciaPct, params.MargenMinimoAlertaPct)
	desgloseSugerido := buildBreakdown(
		precioSugerido,
		costoMateriaPrima,
		usaCostoEstimadoReceta,
		costoExtras,
		len(extraLines),
		costoMerma,
		params.MermaCocinaPct,
		costoManoObra,
		activeMin,
		params.TarifaHoraTrabajo,
		fromSubs,
		costoServicios,
		serviciosExplicacion,
		fondoCrecimiento,
		params.CrecimientoPct,
		comision,
		params.ComisionPct,
		gananciaSugerida,
		estadoSugerido,
	)

	// 6. Evaluación de precio fijado o simulado
	var fixedEval *FixedPriceEval
	var targetPrice float64
	esSimulado := false
	if input.PrecioVentaSimulado != nil && *input.PrecioVentaSimulado > 0 {
		targetPrice = roundCOP(*input.PrecioVentaSimulado)
		esSimulado = true
	} else if rec.PrecioVentaFijado != nil && *rec.PrecioVentaFijado > 0 {
		targetPrice = roundCOP(*rec.PrecioVentaFijado * scaled.Factor)
	}

	estadoFinal := estadoSugerido
	if targetPrice > 0 {
		crecFij := roundCOP(targetPrice * (params.CrecimientoPct / 100.0))
		comFij := roundCOP(targetPrice * (params.ComisionPct / 100.0))
		ganReal := targetPrice - cot - crecFij - comFij
		margenReal := units.Round2((ganReal / targetPrice) * 100.0)
		estFij := evaluateMarginStatus(costoIncompleto, usaEstimados, margenReal, params.MargenGananciaPct, params.MargenMinimoAlertaPct)

		precioFijPorUnidad := 0.0
		ganRealPorUnidad := 0.0
		if yield > 0 {
			precioFijPorUnidad = roundCOP(targetPrice / yield)
			ganRealPorUnidad = roundCOP(ganReal / yield)
		}

		fixedEval = &FixedPriceEval{
			PrecioFijado:          targetPrice,
			PrecioPorUnidad:       precioFijPorUnidad,
			DiferenciaVsSugerido:  targetPrice - precioSugerido,
			FondoCrecimientoCOP:   crecFij,
			ComisionCOP:           comFij,
			GananciaRealCOP:       ganReal,
			GananciaRealPorUnidad: ganRealPorUnidad,
			MargenRealPct:         margenReal,
			EstadoMargen:          estFij,
			EsSimulado:            esSimulado,
			Desglose: buildBreakdown(
				targetPrice,
				costoMateriaPrima,
				usaCostoEstimadoReceta,
				costoExtras,
				len(extraLines),
				costoMerma,
				params.MermaCocinaPct,
				costoManoObra,
				activeMin,
				params.TarifaHoraTrabajo,
				fromSubs,
				costoServicios,
				serviciosExplicacion,
				crecFij,
				params.CrecimientoPct,
				comFij,
				params.ComisionPct,
				ganReal,
				estFij,
			),
		}
		estadoFinal = estFij
	}

	var alertas []string
	if !cfg.Configurado {
		alertas = append(alertas, "Aún no has configurado tus tarifas y márgenes globales en Costos.")
	}
	if costoIncompleto {
		alertas = append(alertas, fmt.Sprintf("Faltan precios en %d ingrediente(s); el costo bruto está incompleto.", len(missingPrices)))
	}
	if usaCostoEstimadoReceta {
		alertas = append(alertas, "Usando costo estimado rápido de materia prima para esta receta.")
	}
	if fixedEval != nil {
		switch fixedEval.EstadoMargen {
		case EstadoPerdida:
			alertas = append(alertas, "El precio fijado no cubre el costo operativo: estás vendiendo a pérdida.")
		case EstadoAlerta:
			alertas = append(alertas, fmt.Sprintf("El margen real (%.1f%%) está por debajo de tu mínimo configurado (%.1f%%).", fixedEval.MargenRealPct, params.MargenMinimoAlertaPct))
		case EstadoAtencion:
			alertas = append(alertas, fmt.Sprintf("El margen real (%.1f%%) está por debajo de tu objetivo (%.1f%%).", fixedEval.MargenRealPct, params.MargenGananciaPct))
		}
	}

	return &CostResult{
		RecetaID:                  rec.ID,
		Nombre:                    rec.Nombre,
		Factor:                    scaled.Factor,
		RendimientoEsperado:       scaled.RendimientoEsperado,
		UnidadRendimiento:         scaled.UnidadRendimiento,
		Moneda:                    "COP",
		Configurado:               cfg.Configurado,
		CostoIncompleto:           costoIncompleto,
		UsaEstimados:              usaEstimados,
		UsaCostoEstimadoReceta:    usaCostoEstimadoReceta,
		IngredientesSinPrecio:     missingPrices,
		Alertas:                   alertas,
		Ingredientes:              ingLines,
		Extras:                    extraLines,
		TiempoActivoMin:           activeMin,
		TiempoHornoMin:            ovenMin,
		TiempoIncluyeSubrecetas:   fromSubs,
		ParametrosAplicados:       params,
		CostoMateriaPrima:         costoMateriaPrima,
		CostoExtras:               costoExtras,
		CostoBruto:                costoBruto,
		CostoBrutoPorUnidad:       costoBrutoPorUnidad,
		CostoMermaCocina:          costoMerma,
		CostoManoObra:             costoManoObra,
		CostoServicios:            costoServicios,
		CostoOperativoTotal:       cot,
		CostoPorUnidad:            costoPorUnidad,
		PrecioBaseSinRedondeo:     units.Round2(precioBase),
		PrecioSugerido:            precioSugerido,
		PrecioSugeridoPorUnidad:   precioSugeridoPorUnidad,
		AjusteRedondeo:            ajusteRedondeo,
		FondoCrecimientoCOP:       fondoCrecimiento,
		ComisionCOP:               comision,
		GananciaSugeridaCOP:       gananciaSugerida,
		GananciaSugeridaPorUnidad: gananciaSugeridaPorUnidad,
		MargenGananciaEfectivoPct: margenEfectivoPct,
		DesglosePrecioSugerido:    desgloseSugerido,
		PrecioFijadoEval:          fixedEval,
		EstadoMargen:              estadoFinal,
	}, nil
}

func resolveParams(cfg Config, rec *recipe.Recipe, in CalculateInput) (EffectiveParams, error) {
	p := EffectiveParams{
		ModoServicios:         cfg.ModoServicios,
		TarifaHoraTrabajo:     cfg.TarifaHoraTrabajo,
		ServiciosPct:          cfg.ServiciosPct,
		CostoHoraHorno:        cfg.CostoHoraHorno,
		GastosFijosMensuales:  cfg.GastosFijosMensuales,
		HorasProductivasMes:   cfg.HorasProductivasMes,
		MermaCocinaPct:        cfg.MermaCocinaPct,
		CrecimientoPct:        cfg.CrecimientoPct,
		MargenGananciaPct:     cfg.MargenGananciaPct,
		MargenMinimoAlertaPct: cfg.MargenMinimoAlertaPct,
		ComisionPct:           cfg.ComisionPct,
		RedondeoCOP:           cfg.RedondeoCOP,
	}

	// Overrides guardados en la receta
	if rec.MargenGananciaPct != nil {
		p.MargenGananciaPct = *rec.MargenGananciaPct
	}
	if rec.CrecimientoPct != nil {
		p.CrecimientoPct = *rec.CrecimientoPct
	}
	if rec.ComisionPct != nil {
		p.ComisionPct = *rec.ComisionPct
	}
	if rec.MermaCocinaPct != nil {
		p.MermaCocinaPct = *rec.MermaCocinaPct
	}
	if rec.ServiciosPct != nil {
		p.ServiciosPct = *rec.ServiciosPct
	}

	// Overrides temporales de simulación
	if in.ModoServicios != nil {
		m := strings.ToLower(strings.TrimSpace(*in.ModoServicios))
		if m != ModoServiciosPorcentaje && m != ModoServiciosDetallado {
			return EffectiveParams{}, fmt.Errorf("%w: modo_servicios inválido", ErrInvalidInput)
		}
		p.ModoServicios = m
	}
	if in.TarifaHoraTrabajo != nil {
		if *in.TarifaHoraTrabajo < 0 {
			return EffectiveParams{}, fmt.Errorf("%w: tarifa_hora_trabajo no puede ser negativa", ErrInvalidInput)
		}
		p.TarifaHoraTrabajo = *in.TarifaHoraTrabajo
	}
	if in.ServiciosPct != nil {
		if *in.ServiciosPct < 0 {
			return EffectiveParams{}, fmt.Errorf("%w: servicios_pct no puede ser negativo", ErrInvalidInput)
		}
		p.ServiciosPct = *in.ServiciosPct
	}
	if in.MermaCocinaPct != nil {
		if *in.MermaCocinaPct < 0 {
			return EffectiveParams{}, fmt.Errorf("%w: merma_cocina_pct no puede ser negativo", ErrInvalidInput)
		}
		p.MermaCocinaPct = *in.MermaCocinaPct
	}
	if in.CrecimientoPct != nil {
		if *in.CrecimientoPct < 0 {
			return EffectiveParams{}, fmt.Errorf("%w: crecimiento_pct no puede ser negativo", ErrInvalidInput)
		}
		p.CrecimientoPct = *in.CrecimientoPct
	}
	if in.MargenGananciaPct != nil {
		if *in.MargenGananciaPct < 0 {
			return EffectiveParams{}, fmt.Errorf("%w: margen_ganancia_pct no puede ser negativo", ErrInvalidInput)
		}
		p.MargenGananciaPct = *in.MargenGananciaPct
	}
	if in.ComisionPct != nil {
		if *in.ComisionPct < 0 {
			return EffectiveParams{}, fmt.Errorf("%w: comision_pct no puede ser negativo", ErrInvalidInput)
		}
		p.ComisionPct = *in.ComisionPct
	}
	if in.RedondeoCOP != nil {
		if !isValidRounding(*in.RedondeoCOP) {
			return EffectiveParams{}, fmt.Errorf("%w: redondeo_cop inválido", ErrInvalidInput)
		}
		p.RedondeoCOP = *in.RedondeoCOP
	}

	if p.CrecimientoPct+p.MargenGananciaPct+p.ComisionPct >= 95 {
		return EffectiveParams{}, ErrInvalidMargins
	}

	return p, nil
}

func buildBreakdown(
	totalPrice float64,
	materiaPrima float64,
	usaEstimadoReceta bool,
	extras float64,
	extrasCount int,
	merma float64,
	mermaPct float64,
	manoObra float64,
	activeMin float64,
	tarifaHora float64,
	fromSubs bool,
	servicios float64,
	serviciosExp string,
	crecimiento float64,
	crecimientoPct float64,
	comision float64,
	comisionPct float64,
	ganancia float64,
	estadoMargen string,
) []BreakdownItem {
	pctOf := func(v float64) float64 {
		if totalPrice <= 0 {
			return 0
		}
		return units.Round2((v / totalPrice) * 100.0)
	}

	mpExp := "Ingredientes directos y sub-recetas consolidadas"
	if usaEstimadoReceta {
		mpExp = "Costo estimado rápido definido para la receta"
	}

	moExp := fmt.Sprintf("%.0f min activos × $ %.0f/h", activeMin, tarifaHora)
	if fromSubs {
		moExp += " (incluye sub-recetas)"
	}

	ganTono := "success"
	switch estadoMargen {
	case EstadoPerdida, EstadoAlerta:
		ganTono = "danger"
	case EstadoAtencion:
		ganTono = "warning"
	}

	items := []BreakdownItem{
		{
			Clave:        "materia_prima",
			Etiqueta:     "Materia prima",
			MontoCOP:     materiaPrima,
			PctDelPrecio: pctOf(materiaPrima),
			Explicacion:  mpExp,
			Tono:         "mint",
		},
	}

	if extras > 0 || extrasCount > 0 {
		items = append(items, BreakdownItem{
			Clave:        "empaques_extras",
			Etiqueta:     "Empaques y costos extra",
			MontoCOP:     extras,
			PctDelPrecio: pctOf(extras),
			Explicacion:  fmt.Sprintf("%d concepto(s) adicionales o estimados", extrasCount),
			Tono:         "berry",
		})
	}
	if merma > 0 {
		items = append(items, BreakdownItem{
			Clave:        "merma_cocina",
			Etiqueta:     "Imprevistos / merma",
			MontoCOP:     merma,
			PctDelPrecio: pctOf(merma),
			Explicacion:  fmt.Sprintf("%.1f%% sobre materia prima", mermaPct),
			Tono:         "accent",
		})
	}
	if manoObra > 0 || activeMin > 0 {
		items = append(items, BreakdownItem{
			Clave:        "mano_obra",
			Etiqueta:     "Mano de obra (tu tiempo)",
			MontoCOP:     manoObra,
			PctDelPrecio: pctOf(manoObra),
			Explicacion:  moExp,
			Tono:         "accent",
		})
	}
	if servicios > 0 {
		items = append(items, BreakdownItem{
			Clave:        "servicios",
			Etiqueta:     "Servicios y equipo",
			MontoCOP:     servicios,
			PctDelPrecio: pctOf(servicios),
			Explicacion:  serviciosExp,
			Tono:         "sky",
		})
	}
	if crecimiento > 0 {
		items = append(items, BreakdownItem{
			Clave:        "crecimiento",
			Etiqueta:     "Fondo de crecimiento",
			MontoCOP:     crecimiento,
			PctDelPrecio: pctOf(crecimiento),
			Explicacion:  fmt.Sprintf("%.1f%% sobre el precio para reinvertir", crecimientoPct),
			Tono:         "brand",
		})
	}
	if comision > 0 {
		items = append(items, BreakdownItem{
			Clave:        "comision",
			Etiqueta:     "Comisión / impuestos",
			MontoCOP:     comision,
			PctDelPrecio: pctOf(comision),
			Explicacion:  fmt.Sprintf("%.1f%% sobre el precio de venta", comisionPct),
			Tono:         "info",
		})
	}

	ganExp := "Utilidad libre que te queda tras cubrir todos los costos"
	if ganancia < 0 {
		ganExp = "El precio actual no alcanza a cubrir tus costos operativos"
	}

	items = append(items, BreakdownItem{
		Clave:        "ganancia_neta",
		Etiqueta:     "Ganancia neta",
		MontoCOP:     ganancia,
		PctDelPrecio: pctOf(ganancia),
		Explicacion:  ganExp,
		Tono:         ganTono,
	})

	return items
}

func evaluateMarginStatus(costoIncompleto, usaEstimados bool, margenActual, margenObjetivo, margenMinimo float64) string {
	if costoIncompleto && !usaEstimados {
		return EstadoIncompleto
	}
	if margenActual < 0 {
		return EstadoPerdida
	}
	if margenMinimo > 0 && margenActual < margenMinimo {
		return EstadoAlerta
	}
	if margenObjetivo > 0 && margenActual < margenObjetivo-0.5 {
		return EstadoAtencion
	}
	return EstadoSaludable
}

func isValidRounding(r int) bool {
	return r == 0 || r == 100 || r == 500 || r == 1000
}

func roundCOP(v float64) float64 {
	return math.Round(v)
}

func applyRoundingCOP(v float64, step int) float64 {
	if v <= 0 {
		return 0
	}
	if step <= 0 {
		return math.Round(v)
	}
	return math.Ceil(v/float64(step)) * float64(step)
}
