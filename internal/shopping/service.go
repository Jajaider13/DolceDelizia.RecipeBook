package shopping

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/order"
	"DolceDelizia.RecipeBook/internal/pantry"
	"DolceDelizia.RecipeBook/internal/recipe"
	"DolceDelizia.RecipeBook/internal/units"
)

type Service struct {
	orderSvc      *order.Service
	recipeSvc     *recipe.Service
	ingredientSvc *ingredient.Service
	pantrySvc     *pantry.Service
}

func NewService(
	orderSvc *order.Service,
	recipeSvc *recipe.Service,
	ingredientSvc *ingredient.Service,
	pantrySvc *pantry.Service,
) *Service {
	return &Service{
		orderSvc:      orderSvc,
		recipeSvc:     recipeSvc,
		ingredientSvc: ingredientSvc,
		pantrySvc:     pantrySvc,
	}
}

type ingAcc struct {
	ingID    int64
	required float64
	origins  map[string]bool
}

func (s *Service) Generate(ctx context.Context, in GenerateInput) (*ShoppingListResult, error) {
	ingList, err := s.ingredientSvc.List(ctx, ingredient.PaginateParams{Limit: 500, Offset: 0})
	if err != nil {
		return nil, err
	}
	ingMap := make(map[int64]ingredient.Ingredient, len(ingList))
	ingByNormName := make(map[string]ingredient.Ingredient, len(ingList))
	for _, ing := range ingList {
		ingMap[int64(ing.ID)] = ing
		ingByNormName[units.NormalizeText(ing.Nombre)] = ing
	}

	pantryList, err := s.pantrySvc.List(ctx, pantry.ListParams{Limit: 500, Offset: 0})
	if err != nil {
		return nil, err
	}

	accMap := make(map[int64]*ingAcc)
	addReq := func(ingID int64, qty float64, unit string, origin string) {
		ing, ok := ingMap[ingID]
		if !ok {
			return
		}
		qtyBase := qty
		if conv, convOK := units.Convert(qty, unit, ing.UnidadBase); convOK {
			qtyBase = conv
		}
		acc, exists := accMap[ingID]
		if !exists {
			acc = &ingAcc{ingID: ingID, origins: make(map[string]bool)}
			accMap[ingID] = acc
		}
		acc.required += qtyBase
		acc.origins[origin] = true
	}

	ordersIncluded := make([]string, 0, len(in.OrderIDs))
	recipesIncluded := make([]string, 0, len(in.Recipes))

	// 1. Consolidar pedidos seleccionados
	for _, ordID := range in.OrderIDs {
		if ordID <= 0 {
			continue
		}
		ord, err := s.orderSvc.GetByID(ctx, ordID)
		if err != nil {
			continue
		}
		ordersIncluded = append(ordersIncluded, ord.Codigo)
		for _, it := range ord.Items {
			if it.Tipo != order.ItemTipoReceta || it.RecetaID == nil || *it.RecetaID <= 0 {
				continue
			}
			f := it.Factor
			if f <= 0 {
				f = 1
			}
			scaled, err := s.recipeSvc.Scale(ctx, *it.RecetaID, recipe.ScaleInput{Factor: &f})
			if err != nil {
				continue
			}
			for _, cons := range scaled.IngredientesConsolidados {
				addReq(cons.IngredienteID, cons.CantidadTotal, cons.Unidad, "pedidos")
			}
		}
	}

	// 2. Consolidar recetas sueltas seleccionadas
	for _, rt := range in.Recipes {
		if rt.RecetaID <= 0 {
			continue
		}
		scaleIn := recipe.ScaleInput{Factor: rt.Factor, TargetYield: rt.TargetYield}
		if scaleIn.Factor == nil && scaleIn.TargetYield == nil {
			one := 1.0
			scaleIn.Factor = &one
		}
		scaled, err := s.recipeSvc.Scale(ctx, rt.RecetaID, scaleIn)
		if err != nil {
			continue
		}
		recipesIncluded = append(recipesIncluded, scaled.Nombre)
		for _, cons := range scaled.IngredientesConsolidados {
			addReq(cons.IngredienteID, cons.CantidadTotal, cons.Unidad, "recetas")
		}
	}

	// 3. Evaluar stock disponible por ingrediente y armar ítems faltantes
	items := make([]ShoppingItem, 0, len(accMap))
	handledPantryIDs := make(map[int64]bool)

	for ingID, acc := range accMap {
		ing := ingMap[ingID]
		avail, matchedIDs, incompatNote := findPantryStock(pantryList, ingID, ing.Nombre, ing.UnidadBase)
		for _, pid := range matchedIDs {
			handledPantryIDs[pid] = true
		}

		missing := acc.required - avail
		if in.IncludeLowStock {
			// Si además está por debajo de su punto de reorden en despensa, asegurar al menos reponer hasta el punto de reorden.
			for _, p := range pantryList {
				if p.StockBajo && matchesIngredient(p, ingID, ing.Nombre) {
					if reorderBase, ok := units.Convert(p.PuntoReorden-p.Cantidad, p.Unidad, ing.UnidadBase); ok && reorderBase > missing {
						missing = reorderBase
						acc.origins["stock_bajo"] = true
					}
				}
			}
		}

		if missing <= 0.001 {
			continue
		}

		var pantryPtr *int64
		if len(matchedIDs) > 0 {
			pid := matchedIDs[0]
			pantryPtr = &pid
		}
		idCopy := ingID
		item := buildIngredientShoppingItem(
			&idCopy,
			pantryPtr,
			ing,
			sortedKeys(acc.origins),
			units.Round2(acc.required),
			units.Round2(avail),
			units.Round2(missing),
			incompatNote,
		)
		items = append(items, item)
	}

	// 4. Si IncludeLowStock, agregar ítems de despensa con stock bajo que no fueron cubiertos arriba
	if in.IncludeLowStock {
		for _, p := range pantryList {
			if !p.StockBajo || handledPantryIDs[p.ID] {
				continue
			}
			needed := p.PuntoReorden - p.Cantidad
			if needed <= 0 {
				needed = 1
			}

			var matchedIng *ingredient.Ingredient
			if p.IngredienteID != nil {
				if ing, ok := ingMap[*p.IngredienteID]; ok {
					matchedIng = &ing
				}
			} else if ing, ok := ingByNormName[units.NormalizeText(p.Nombre)]; ok {
				matchedIng = &ing
			}

			pid := p.ID
			if matchedIng != nil {
				ingID := int64(matchedIng.ID)
				if _, already := accMap[ingID]; already {
					continue
				}
				qtyBase, ok := units.Convert(needed, p.Unidad, matchedIng.UnidadBase)
				availBase, _ := units.Convert(p.Cantidad, p.Unidad, matchedIng.UnidadBase)
				reqBase, _ := units.Convert(p.PuntoReorden, p.Unidad, matchedIng.UnidadBase)
				if !ok {
					qtyBase = needed
					availBase = p.Cantidad
					reqBase = p.PuntoReorden
				}
				item := buildIngredientShoppingItem(
					&ingID,
					&pid,
					*matchedIng,
					[]string{"stock_bajo"},
					units.Round2(reqBase),
					units.Round2(availBase),
					units.Round2(qtyBase),
					"",
				)
				items = append(items, item)
			} else {
				items = append(items, ShoppingItem{
					Key:          fmt.Sprintf("pantry:%d", p.ID),
					PantryItemID: &pid,
					Nombre:       p.Nombre,
					Tipo:         "materia_prima",
					Origenes:     []string{"stock_bajo"},
					UnidadBase:   p.Unidad,
					Requerido:    units.Round2(p.PuntoReorden),
					EnDespensa:   units.Round2(p.Cantidad),
					Faltante:     units.Round2(needed),
					SinPrecio:    true,
				})
			}
		}
	}

	sort.Slice(items, func(i, j int) bool {
		return units.NormalizeText(items[i].Nombre) < units.NormalizeText(items[j].Nombre)
	})

	totalBudget := 0.0
	noPriceCount := 0
	for _, it := range items {
		totalBudget += it.CostoEstimadoCOP
		if it.SinPrecio {
			noPriceCount++
		}
	}

	return &ShoppingListResult{
		Items:                  items,
		TotalItems:             len(items),
		PresupuestoEstimadoCOP: math.Round(totalBudget),
		ItemsSinPrecio:         noPriceCount,
		PedidosIncluidos:       ordersIncluded,
		RecetasIncluidas:       recipesIncluded,
	}, nil
}

func (s *Service) RecordPurchase(ctx context.Context, in PurchaseInput) (*PurchaseResult, error) {
	if in.CantidadComprada <= 0 {
		return nil, fmt.Errorf("%w: cantidad_comprada debe ser mayor a 0", ErrInvalidInput)
	}
	in.Nombre = strings.TrimSpace(in.Nombre)
	in.Unidad = strings.ToLower(strings.TrimSpace(in.Unidad))
	in.Proveedor = strings.TrimSpace(in.Proveedor)
	in.Notas = strings.TrimSpace(in.Notas)

	var ing *ingredient.Ingredient
	if in.IngredienteID != nil && *in.IngredienteID > 0 {
		found, err := s.ingredientSvc.GetByID(ctx, *in.IngredienteID)
		if err != nil {
			return nil, fmt.Errorf("%w: ingrediente no encontrado", ErrNotFound)
		}
		ing = found
		if in.Nombre == "" {
			in.Nombre = found.Nombre
		}
		if in.Unidad == "" {
			in.Unidad = found.UnidadBase
		}
	}

	if in.Nombre == "" {
		return nil, fmt.Errorf("%w: nombre del insumo es obligatorio", ErrInvalidInput)
	}
	if in.Unidad == "" {
		in.Unidad = "ud"
	}

	// 1. Sumar al stock en Mi Despensa (o crear si no existe)
	pantryList, err := s.pantrySvc.List(ctx, pantry.ListParams{Limit: 500, Offset: 0})
	if err != nil {
		return nil, err
	}

	var matchedPantry *pantry.Item
	if in.PantryItemID != nil && *in.PantryItemID > 0 {
		for i := range pantryList {
			if pantryList[i].ID == *in.PantryItemID {
				matchedPantry = &pantryList[i]
				break
			}
		}
	}
	if matchedPantry == nil && in.IngredienteID != nil && *in.IngredienteID > 0 {
		for i := range pantryList {
			if pantryList[i].IngredienteID != nil && *pantryList[i].IngredienteID == *in.IngredienteID {
				matchedPantry = &pantryList[i]
				break
			}
		}
	}
	if matchedPantry == nil {
		normName := units.NormalizeText(in.Nombre)
		for i := range pantryList {
			if units.NormalizeText(pantryList[i].Nombre) == normName {
				matchedPantry = &pantryList[i]
				break
			}
		}
	}

	var savedPantry *pantry.Item
	if matchedPantry != nil {
		if addQty, convOK := units.Convert(in.CantidadComprada, in.Unidad, matchedPantry.Unidad); convOK {
			newQty := units.Round2(matchedPantry.Cantidad + addQty)
			upd := pantry.UpdateInput{Cantidad: &newQty}
			if matchedPantry.IngredienteID == nil && in.IngredienteID != nil && *in.IngredienteID > 0 {
				upd.IngredienteID = in.IngredienteID
			}
			savedPantry, err = s.pantrySvc.Update(ctx, matchedPantry.ID, upd)
			if err != nil {
				return nil, fmt.Errorf("sumando stock en despensa: %w", err)
			}
		}
	}

	if savedPantry == nil {
		cat := "reposteria"
		if ing != nil && ing.Tipo == ingredient.TipoEmpaque {
			cat = "otros"
		}
		savedPantry, err = s.pantrySvc.Create(ctx, pantry.CreateInput{
			IngredienteID: in.IngredienteID,
			Nombre:        in.Nombre,
			Categoria:     cat,
			Cantidad:      units.Round2(in.CantidadComprada),
			Unidad:        in.Unidad,
			Notas:         in.Notas,
		})
		if err != nil {
			return nil, fmt.Errorf("creando insumo en despensa: %w", err)
		}
	}

	// 2. Actualizar precio del ingrediente si el usuario lo solicitó
	priceUpdated := false
	if in.ActualizarPrecio && ing != nil && in.PrecioTotalCOP != nil && *in.PrecioTotalCOP > 0 {
		upd := ingredient.UpdateInput{}
		note := in.Notas
		if note == "" {
			note = "Actualizado desde Compras"
		}
		upd.PrecioNotas = &note
		if in.Proveedor != "" {
			p := in.Proveedor
			upd.Proveedor = &p
		}

		if in.PaquetesComprados != nil && *in.PaquetesComprados > 0 && ing.CantidadCompra > 0 {
			perPack := math.Round(*in.PrecioTotalCOP / *in.PaquetesComprados)
			upd.PrecioCompra = &perPack
		} else {
			totalP := math.Round(*in.PrecioTotalCOP)
			qty := in.CantidadComprada
			u := in.Unidad
			upd.PrecioCompra = &totalP
			upd.CantidadCompra = &qty
			upd.UnidadCompra = &u
		}

		updatedIng, err := s.ingredientSvc.Update(ctx, int64(ing.ID), upd)
		if err != nil {
			return nil, fmt.Errorf("actualizando precio de ingrediente: %w", err)
		}
		ing = updatedIng
		priceUpdated = true
	}

	return &PurchaseResult{
		PantryItem:   savedPantry,
		Ingredient:   ing,
		PriceUpdated: priceUpdated,
	}, nil
}

func buildIngredientShoppingItem(
	ingID *int64,
	pantryID *int64,
	ing ingredient.Ingredient,
	origins []string,
	req, avail, missing float64,
	incompatNote string,
) ShoppingItem {
	item := ShoppingItem{
		Key:           fmt.Sprintf("ing:%d", ing.ID),
		IngredienteID: ingID,
		PantryItemID:  pantryID,
		Nombre:        ing.Nombre,
		Tipo:          ing.Tipo,
		Proveedor:     ing.Proveedor,
		Origenes:      origins,
		UnidadBase:    ing.UnidadBase,
		Requerido:     req,
		EnDespensa:    avail,
		Faltante:      missing,
		NotaDespensa:  incompatNote,
	}

	if ing.PrecioCompra > 0 && ing.CantidadCompra > 0 {
		uCompra := ing.UnidadCompra
		if uCompra == "" {
			uCompra = ing.UnidadBase
		}
		if packBase, ok := units.Convert(ing.CantidadCompra, uCompra, ing.UnidadBase); ok && packBase > 0 {
			packs := int(math.Ceil(missing / packBase))
			if packs < 1 {
				packs = 1
			}
			item.TienePresentacion = true
			item.PaquetesSugeridos = packs
			item.CantidadCompraUnit = ing.CantidadCompra
			item.UnidadCompra = uCompra
			item.CantidadSugeridaCompra = units.Round2(float64(packs) * ing.CantidadCompra)
			item.PrecioPaqueteCOP = math.Round(ing.PrecioCompra)
			item.CostoEstimadoCOP = math.Round(float64(packs) * ing.PrecioCompra)
			return item
		}
	}

	if ing.TienePrecio && ing.CostoPorUnidadBase > 0 {
		item.CostoEstimadoCOP = math.Round(missing * ing.CostoPorUnidadBase)
		return item
	}

	item.SinPrecio = true
	return item
}

func findPantryStock(list []pantry.Item, ingID int64, ingName, targetUnit string) (float64, []int64, string) {
	total := 0.0
	var matchedIDs []int64
	var incompat []string

	for _, p := range list {
		if !matchesIngredient(p, ingID, ingName) {
			continue
		}
		matchedIDs = append(matchedIDs, p.ID)
		if conv, ok := units.Convert(p.Cantidad, p.Unidad, targetUnit); ok {
			total += conv
		} else if p.Cantidad > 0 {
			incompat = append(incompat, fmt.Sprintf("%g %s", units.Round2(p.Cantidad), p.Unidad))
		}
	}

	note := ""
	if len(incompat) > 0 {
		note = "En despensa (otra unidad): " + strings.Join(incompat, " + ")
	}
	return total, matchedIDs, note
}

func matchesIngredient(p pantry.Item, ingID int64, ingName string) bool {
	if p.IngredienteID != nil && *p.IngredienteID == ingID {
		return true
	}
	return p.IngredienteID == nil && units.NormalizeText(p.Nombre) == units.NormalizeText(ingName)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
