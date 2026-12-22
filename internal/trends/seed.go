package trends

// Fuentes semilla públicas de Pinterest (perfiles y tableros de repostería).
// El usuario puede desactivarlas, borrarlas o agregar sus propios tableros.
var defaultSources = []CreateSourceInput{
	{Nombre: "Sally's Baking Addiction", Tipo: SourcePinterest, URL: "https://www.pinterest.com/sallysbakeblog/", Idioma: "en"},
	{Nombre: "Preppy Kitchen", Tipo: SourcePinterest, URL: "https://www.pinterest.com/preppykitchen/", Idioma: "en"},
	{Nombre: "Broma Bakery", Tipo: SourcePinterest, URL: "https://www.pinterest.com/bromabakery/", Idioma: "en"},
	{Nombre: "Handle the Heat", Tipo: SourcePinterest, URL: "https://www.pinterest.com/handletheheat/", Idioma: "en"},
	{Nombre: "Sugar Spun Run", Tipo: SourcePinterest, URL: "https://www.pinterest.com/sugarspunrun/", Idioma: "en"},
	{Nombre: "Minimalist Baker", Tipo: SourcePinterest, URL: "https://www.pinterest.com/minimalistbaker/", Categoria: "saludables", Idioma: "en"},
	{Nombre: "Bigger Bolder Baking", Tipo: SourcePinterest, URL: "https://www.pinterest.com/gemmastafford/", Idioma: "en"},
	{Nombre: "Liv for Cake", Tipo: SourcePinterest, URL: "https://www.pinterest.com/livforcake/", Categoria: "tortas", Idioma: "en"},
	{Nombre: "RecetasGratis", Tipo: SourcePinterest, URL: "https://www.pinterest.com/recetasgratis/", Idioma: "es"},
	{Nombre: "Kiwilimón", Tipo: SourcePinterest, URL: "https://www.pinterest.com/kiwilimon/", Idioma: "es"},
	{Nombre: "Directo al Paladar", Tipo: SourcePinterest, URL: "https://www.pinterest.com/directopaladar/", Idioma: "es"},
}
