package recipe

type CreateInput struct {
	Nombre            string
	Descripcion       string
	Clasificacion     string
	RendimientoBase   float64
	UnidadRendimiento string
	EsFavorita        bool
	Ingredientes      []RecipeIngredient
	SubRecetas        []RecipeSubRecipe
	Pasos             []RecipeStep
}

type UpdateInput struct {
	Nombre            *string
	Descripcion       *string
	Clasificacion     *string
	RendimientoBase   *float64
	UnidadRendimiento *string
	EsFavorita        *bool
	Ingredientes      *[]RecipeIngredient
	SubRecetas        *[]RecipeSubRecipe
	Pasos             *[]RecipeStep
}

type PaginateParams struct {
	Limit         int
	Offset        int
	Clasificacion string
	Favorita      *bool
}
