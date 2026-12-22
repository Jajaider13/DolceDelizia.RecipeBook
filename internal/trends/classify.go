package trends

import (
	"regexp"
	"strings"

	"DolceDelizia.RecipeBook/internal/units"
)

type categoryDef struct {
	Slug     string
	Label    string
	Thematic bool
	Keywords []string
}

const (
	otrosSlug  = "otros"
	otrosLabel = "Otras ideas"
)

// categoryDefs está ordenado por prioridad: las categorías de "tipo de postre"
// se evalúan primero; las temáticas (chocolate, festivos, saludables) solo son
// categoría principal si no hubo coincidencia de tipo, pero siempre se agregan como etiqueta.
var categoryDefs = []categoryDef{
	{Slug: "cheesecakes", Label: "Cheesecakes", Keywords: []string{
		"cheesecake", "cheesecakes", "tarta de queso", "pay de queso", "pastel de queso",
	}},
	{Slug: "cupcakes", Label: "Cupcakes y muffins", Keywords: []string{
		"cupcake", "cupcakes", "muffin", "muffins", "magdalena", "magdalenas", "mantecada", "mantecadas",
	}},
	{Slug: "brownies", Label: "Brownies y barras", Keywords: []string{
		"brownie", "brownies", "blondie", "blondies", "bars", "barritas", "barras",
	}},
	{Slug: "galletas", Label: "Galletas", Keywords: []string{
		"galleta", "galletas", "galletitas", "cookie", "cookies", "biscotti", "alfajor", "alfajores",
		"macaron", "macarons", "shortbread", "polvoron", "polvorones", "snickerdoodle", "snickerdoodles",
	}},
	{Slug: "tartas", Label: "Tartas y pies", Keywords: []string{
		"tarta", "tartas", "tartaleta", "tartaletas", "pie", "pies", "pay", "galette", "crumble", "cobbler",
	}},
	{Slug: "postres-frios", Label: "Postres fríos y sin horno", Keywords: []string{
		"helado", "helados", "ice cream", "mousse", "panna cotta", "pannacotta", "gelatina", "flan",
		"no bake", "sin horno", "semifreddo", "tiramisu", "parfait", "pudin", "pudding", "natilla",
		"natillas", "arroz con leche", "paleta", "paletas", "popsicle", "popsicles", "postre frio",
		"postres frios", "sorbete", "sorbet",
	}},
	{Slug: "panaderia", Label: "Panadería", Keywords: []string{
		"pan", "panes", "bread", "breads", "brioche", "croissant", "croissants", "cinnamon roll",
		"cinnamon rolls", "rolls", "donut", "donuts", "dona", "donas", "doughnut", "doughnuts",
		"focaccia", "bagel", "bagels", "babka", "rosca", "roscon", "scone", "scones", "sourdough",
		"masa madre", "bollo", "bollos", "churro", "churros",
	}},
	{Slug: "tortas", Label: "Tortas y pasteles", Keywords: []string{
		"torta", "tortas", "pastel", "pasteles", "cake", "cakes", "bizcocho", "bizcochos", "bundt",
		"keke", "queque", "red velvet", "tres leches", "layer cake", "sheet cake", "pound cake",
		"roll cake", "brazo gitano", "selva negra",
	}},
	{Slug: "bebidas", Label: "Bebidas dulces", Keywords: []string{
		"smoothie", "smoothies", "batido", "batidos", "latte", "frappe", "frappuccino", "malteada",
		"malteadas", "milkshake", "milkshakes", "hot chocolate", "chocolate caliente", "bebida",
		"bebidas", "drink", "drinks", "limonada",
	}},
	{Slug: "chocolate", Label: "Chocolate", Thematic: true, Keywords: []string{
		"chocolate", "chocolates", "cacao", "cocoa", "ganache", "trufa", "trufas", "truffle",
		"truffles", "fudge", "nutella",
	}},
	{Slug: "festivos", Label: "Fechas especiales", Thematic: true, Keywords: []string{
		"navidad", "navideno", "navidena", "navidenos", "navidenas", "christmas", "halloween",
		"san valentin", "valentine", "valentines", "pascua", "easter", "thanksgiving",
		"accion de gracias", "cumpleanos", "birthday", "ano nuevo", "new year", "dia de las madres",
		"mothers day",
	}},
	{Slug: "saludables", Label: "Saludables", Thematic: true, Keywords: []string{
		"saludable", "saludables", "healthy", "vegano", "vegana", "veganos", "veganas", "vegan",
		"sin gluten", "gluten free", "keto", "sin azucar", "sugar free", "proteina", "protein",
		"avena", "oat", "oats", "paleo", "fit",
	}},
}

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

func normalizeForMatch(s string) string {
	return " " + strings.TrimSpace(nonAlnumRe.ReplaceAllString(units.NormalizeText(s), " ")) + " "
}

// Classify devuelve la categoría principal y todas las etiquetas detectadas.
func Classify(texts ...string) (string, []string) {
	joined := normalizeForMatch(strings.Join(texts, " "))
	primary := ""
	firstThematic := ""
	tags := make([]string, 0, 4)

	for _, def := range categoryDefs {
		for _, kw := range def.Keywords {
			if strings.Contains(joined, " "+kw+" ") {
				tags = append(tags, def.Slug)
				if def.Thematic {
					if firstThematic == "" {
						firstThematic = def.Slug
					}
				} else if primary == "" {
					primary = def.Slug
				}
				break
			}
		}
	}

	if primary == "" {
		primary = firstThematic
	}
	if primary == "" {
		primary = otrosSlug
	}
	return primary, tags
}

func IsValidCategory(slug string) bool {
	if slug == otrosSlug {
		return true
	}
	for _, def := range categoryDefs {
		if def.Slug == slug {
			return true
		}
	}
	return false
}

func CategoryLabel(slug string) string {
	for _, def := range categoryDefs {
		if def.Slug == slug {
			return def.Label
		}
	}
	return otrosLabel
}

type CategoryInfo struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

func AllCategories() []CategoryInfo {
	out := make([]CategoryInfo, 0, len(categoryDefs)+1)
	for _, def := range categoryDefs {
		out = append(out, CategoryInfo{Slug: def.Slug, Label: def.Label})
	}
	out = append(out, CategoryInfo{Slug: otrosSlug, Label: otrosLabel})
	return out
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}
