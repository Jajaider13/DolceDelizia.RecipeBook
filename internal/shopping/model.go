package shopping

import (
	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/pantry"
)

type RecipeTarget struct {
	RecetaID    int64    `json:"receta_id"`
	Factor      *float64 `json:"factor,omitempty"`
	TargetYield *float64 `json:"target_yield,omitempty"`
}

type GenerateInput struct {
	OrderIDs        []int64        `json:"order_ids,omitempty"`
	Recipes         []RecipeTarget `json:"recipes,omitempty"`
	IncludeLowStock bool           `json:"include_low_stock"`
}

type ShoppingItem struct {
	Key                    string   `json:"key"`
	IngredienteID          *int64   `json:"ingrediente_id,omitempty"`
	PantryItemID           *int64   `json:"pantry_item_id,omitempty"`
	Nombre                 string   `json:"nombre"`
	Tipo                   string   `json:"tipo"`
	Proveedor              string   `json:"proveedor,omitempty"`
	Origenes               []string `json:"origenes"`
	UnidadBase             string   `json:"unidad_base"`
	Requerido              float64  `json:"requerido"`
	EnDespensa             float64  `json:"en_despensa"`
	Faltante               float64  `json:"faltante"`
	TienePresentacion      bool     `json:"tiene_presentacion"`
	PaquetesSugeridos      int      `json:"paquetes_sugeridos,omitempty"`
	CantidadCompraUnit     float64  `json:"cantidad_compra_unit,omitempty"`
	UnidadCompra           string   `json:"unidad_compra,omitempty"`
	CantidadSugeridaCompra float64  `json:"cantidad_sugerida_compra,omitempty"`
	PrecioPaqueteCOP       float64  `json:"precio_paquete_cop,omitempty"`
	CostoEstimadoCOP       float64  `json:"costo_estimado_cop"`
	SinPrecio              bool     `json:"sin_precio"`
	NotaDespensa           string   `json:"nota_despensa,omitempty"`
}

type ShoppingListResult struct {
	Items                  []ShoppingItem `json:"items"`
	TotalItems             int            `json:"total_items"`
	PresupuestoEstimadoCOP float64        `json:"presupuesto_estimado_cop"`
	ItemsSinPrecio         int            `json:"items_sin_precio"`
	PedidosIncluidos       []string       `json:"pedidos_incluidos"`
	RecetasIncluidas       []string       `json:"recetas_incluidas"`
}

type PurchaseInput struct {
	IngredienteID     *int64   `json:"ingrediente_id,omitempty"`
	PantryItemID      *int64   `json:"pantry_item_id,omitempty"`
	Nombre            string   `json:"nombre"`
	CantidadComprada  float64  `json:"cantidad_comprada"`
	Unidad            string   `json:"unidad"`
	PrecioTotalCOP    *float64 `json:"precio_total_cop,omitempty"`
	ActualizarPrecio  bool     `json:"actualizar_precio"`
	PaquetesComprados *float64 `json:"paquetes_comprados,omitempty"`
	Proveedor         string   `json:"proveedor,omitempty"`
	Notas             string   `json:"notas,omitempty"`
}

type PurchaseResult struct {
	PantryItem   *pantry.Item           `json:"pantry_item"`
	Ingredient   *ingredient.Ingredient `json:"ingredient,omitempty"`
	PriceUpdated bool                   `json:"price_updated"`
}
