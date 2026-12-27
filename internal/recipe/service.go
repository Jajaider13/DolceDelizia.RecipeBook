package recipe

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Store interface {
	Create(ctx context.Context, input CreateInput) (*Recipe, error)
	List(ctx context.Context, params PaginateParams) ([]Recipe, error)
	GetByID(ctx context.Context, id int64) (*Recipe, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*Recipe, error)
	SetImagePath(ctx context.Context, id int64, filename string) (*Recipe, error)
	SetFavorite(ctx context.Context, id int64, fav bool) (*Recipe, error)
	Delete(ctx context.Context, id int64) error
}

type Service struct {
	repo     Store
	mediaDir string
}

func NewService(repo Store, mediaDir string) *Service {
	return &Service{repo: repo, mediaDir: mediaDir}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*Recipe, error) {
	input.Nombre = strings.TrimSpace(input.Nombre)
	if input.Nombre == "" {
		return nil, fmt.Errorf("%w: el nombre es obligatorio", ErrInvalidInput)
	}

	input.Descripcion = strings.TrimSpace(input.Descripcion)
	input.Clasificacion = strings.ToLower(strings.TrimSpace(input.Clasificacion))
	if input.Clasificacion == "" {
		input.Clasificacion = "general"
	}

	if input.RendimientoBase <= 0 {
		return nil, fmt.Errorf("%w: rendimiento_base debe ser mayor a 0", ErrInvalidInput)
	}

	input.UnidadRendimiento = strings.ToLower(strings.TrimSpace(input.UnidadRendimiento))
	if input.UnidadRendimiento == "" {
		input.UnidadRendimiento = "g"
	}
	if !isValidYieldUnit(input.UnidadRendimiento) {
		return nil, fmt.Errorf("%w: unidad_rendimiento debe ser 'g', 'ml', 'ud' o 'porciones'", ErrInvalidInput)
	}

	if input.TiempoActivoMin < 0 || input.TiempoHornoMin < 0 {
		return nil, fmt.Errorf("%w: los tiempos no pueden ser negativos", ErrInvalidInput)
	}
	if err := validateOptionalNonNegative("costo_estimado_rapido", input.CostoEstimadoRapido); err != nil {
		return nil, err
	}
	if err := validateOptionalNonNegative("precio_venta_fijado", input.PrecioVentaFijado); err != nil {
		return nil, err
	}
	if err := validateOptionalPct("margen_ganancia_pct", input.MargenGananciaPct, 95); err != nil {
		return nil, err
	}
	if err := validateOptionalPct("crecimiento_pct", input.CrecimientoPct, 95); err != nil {
		return nil, err
	}
	if err := validateOptionalPct("comision_pct", input.ComisionPct, 95); err != nil {
		return nil, err
	}
	if err := validateOptionalPct("merma_cocina_pct", input.MermaCocinaPct, 100); err != nil {
		return nil, err
	}
	if err := validateOptionalPct("servicios_pct", input.ServiciosPct, 500); err != nil {
		return nil, err
	}
	if err := validateOptionalPositive("molde_diametro_cm", input.MoldeDiametroCm); err != nil {
		return nil, err
	}
	if err := validateOptionalPositive("molde_alto_cm", input.MoldeAltoCm); err != nil {
		return nil, err
	}

	if err := validateIngredients(input.Ingredientes); err != nil {
		return nil, err
	}
	if err := validateSubRecipes(0, input.SubRecetas); err != nil {
		return nil, err
	}
	if err := validateSteps(input.Pasos); err != nil {
		return nil, err
	}
	if err := validateExtraCosts(input.CostosExtra); err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, input)
}

func (s *Service) List(ctx context.Context, params PaginateParams) ([]Recipe, error) {
	if params.Limit <= 0 || params.Limit > 200 {
		params.Limit = 50
	}
	if params.Offset < 0 {
		params.Offset = 0
	}
	params.Clasificacion = strings.ToLower(strings.TrimSpace(params.Clasificacion))

	return s.repo.List(ctx, params)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Recipe, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*Recipe, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}

	if input.Nombre == nil &&
		input.Descripcion == nil &&
		input.Clasificacion == nil &&
		input.RendimientoBase == nil &&
		input.UnidadRendimiento == nil &&
		input.EsFavorita == nil &&
		input.TiempoActivoMin == nil &&
		input.TiempoHornoMin == nil &&
		input.SobreescribirTiempoSubrecetas == nil &&
		!input.CostoEstimadoRapido.Set &&
		!input.PrecioVentaFijado.Set &&
		!input.MargenGananciaPct.Set &&
		!input.CrecimientoPct.Set &&
		!input.ComisionPct.Set &&
		!input.MermaCocinaPct.Set &&
		!input.ServiciosPct.Set &&
		!input.MoldeDiametroCm.Set &&
		!input.MoldeAltoCm.Set &&
		input.Ingredientes == nil &&
		input.SubRecetas == nil &&
		input.Pasos == nil &&
		input.CostosExtra == nil {
		return nil, fmt.Errorf("%w: debes enviar al menos un campo para actualizar", ErrInvalidInput)
	}

	if input.Nombre != nil {
		clean := strings.TrimSpace(*input.Nombre)
		if clean == "" {
			return nil, fmt.Errorf("%w: el nombre no puede estar vacío", ErrInvalidInput)
		}
		input.Nombre = &clean
	}

	if input.Descripcion != nil {
		clean := strings.TrimSpace(*input.Descripcion)
		input.Descripcion = &clean
	}

	if input.Clasificacion != nil {
		clean := strings.ToLower(strings.TrimSpace(*input.Clasificacion))
		if clean == "" {
			return nil, fmt.Errorf("%w: clasificacion no puede estar vacía", ErrInvalidInput)
		}
		input.Clasificacion = &clean
	}

	if input.RendimientoBase != nil && *input.RendimientoBase <= 0 {
		return nil, fmt.Errorf("%w: rendimiento_base debe ser mayor a 0", ErrInvalidInput)
	}

	if input.UnidadRendimiento != nil {
		clean := strings.ToLower(strings.TrimSpace(*input.UnidadRendimiento))
		if !isValidYieldUnit(clean) {
			return nil, fmt.Errorf("%w: unidad_rendimiento debe ser 'g', 'ml', 'ud' o 'porciones'", ErrInvalidInput)
		}
		input.UnidadRendimiento = &clean
	}

	if input.TiempoActivoMin != nil && *input.TiempoActivoMin < 0 {
		return nil, fmt.Errorf("%w: tiempo_activo_min no puede ser negativo", ErrInvalidInput)
	}
	if input.TiempoHornoMin != nil && *input.TiempoHornoMin < 0 {
		return nil, fmt.Errorf("%w: tiempo_horno_min no puede ser negativo", ErrInvalidInput)
	}
	if input.CostoEstimadoRapido.Set {
		if err := validateOptionalNonNegative("costo_estimado_rapido", input.CostoEstimadoRapido.Value); err != nil {
			return nil, err
		}
	}
	if input.PrecioVentaFijado.Set {
		if err := validateOptionalNonNegative("precio_venta_fijado", input.PrecioVentaFijado.Value); err != nil {
			return nil, err
		}
	}
	if input.MargenGananciaPct.Set {
		if err := validateOptionalPct("margen_ganancia_pct", input.MargenGananciaPct.Value, 95); err != nil {
			return nil, err
		}
	}
	if input.CrecimientoPct.Set {
		if err := validateOptionalPct("crecimiento_pct", input.CrecimientoPct.Value, 95); err != nil {
			return nil, err
		}
	}
	if input.ComisionPct.Set {
		if err := validateOptionalPct("comision_pct", input.ComisionPct.Value, 95); err != nil {
			return nil, err
		}
	}
	if input.MermaCocinaPct.Set {
		if err := validateOptionalPct("merma_cocina_pct", input.MermaCocinaPct.Value, 100); err != nil {
			return nil, err
		}
	}
	if input.ServiciosPct.Set {
		if err := validateOptionalPct("servicios_pct", input.ServiciosPct.Value, 500); err != nil {
			return nil, err
		}
	}
	if input.MoldeDiametroCm.Set {
		if err := validateOptionalPositive("molde_diametro_cm", input.MoldeDiametroCm.Value); err != nil {
			return nil, err
		}
	}
	if input.MoldeAltoCm.Set {
		if err := validateOptionalPositive("molde_alto_cm", input.MoldeAltoCm.Value); err != nil {
			return nil, err
		}
	}

	if input.Ingredientes != nil {
		if err := validateIngredients(*input.Ingredientes); err != nil {
			return nil, err
		}
	}

	if input.SubRecetas != nil {
		if err := validateSubRecipes(id, *input.SubRecetas); err != nil {
			return nil, err
		}
	}

	if input.Pasos != nil {
		if err := validateSteps(*input.Pasos); err != nil {
			return nil, err
		}
	}

	if input.CostosExtra != nil {
		if err := validateExtraCosts(*input.CostosExtra); err != nil {
			return nil, err
		}
	}

	return s.repo.Update(ctx, id, input)
}

func (s *Service) SaveImage(ctx context.Context, id int64, data []byte) (*Recipe, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: el archivo de imagen está vacío", ErrInvalidInput)
	}
	if s.mediaDir == "" {
		return nil, fmt.Errorf("directorio de imágenes no configurado")
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	ext, ok := imageExtension(http.DetectContentType(data))
	if !ok {
		return nil, fmt.Errorf("%w: formato de imagen no soportado (usa JPG, PNG o WebP)", ErrInvalidInput)
	}

	if err := os.MkdirAll(s.mediaDir, 0o755); err != nil {
		return nil, fmt.Errorf("creando carpeta de imágenes: %w", err)
	}

	filename := fmt.Sprintf("recipe_%d_%d%s", id, time.Now().UnixNano(), ext)
	fullPath := filepath.Join(s.mediaDir, filename)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return nil, fmt.Errorf("guardando imagen en disco: %w", err)
	}

	updated, err := s.repo.SetImagePath(ctx, id, filename)
	if err != nil {
		_ = os.Remove(fullPath)
		return nil, err
	}

	if existing.ImagenPath != "" && existing.ImagenPath != filename {
		_ = os.Remove(filepath.Join(s.mediaDir, filepath.Base(existing.ImagenPath)))
	}

	return updated, nil
}

func (s *Service) DeleteImage(ctx context.Context, id int64) (*Recipe, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	updated, err := s.repo.SetImagePath(ctx, id, "")
	if err != nil {
		return nil, err
	}

	if existing.ImagenPath != "" && s.mediaDir != "" {
		_ = os.Remove(filepath.Join(s.mediaDir, filepath.Base(existing.ImagenPath)))
	}

	return updated, nil
}

func (s *Service) SetFavorite(ctx context.Context, id int64, fav bool) (*Recipe, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.SetFavorite(ctx, id, fav)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}

	existing, _ := s.repo.GetByID(ctx, id)
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	if existing != nil && existing.ImagenPath != "" && s.mediaDir != "" {
		_ = os.Remove(filepath.Join(s.mediaDir, filepath.Base(existing.ImagenPath)))
	}
	return nil
}

func imageExtension(mime string) (string, bool) {
	switch mime {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}

// --- Validadores ---

func isValidYieldUnit(u string) bool {
	switch u {
	case "g", "ml", "ud", "porciones":
		return true
	default:
		return false
	}
}

func isValidExtraCategory(c string) bool {
	switch c {
	case "empaque", "decoracion", "domicilio", "otro":
		return true
	default:
		return false
	}
}

func validateOptionalNonNegative(name string, v *float64) error {
	if v != nil && *v < 0 {
		return fmt.Errorf("%w: %s no puede ser negativo", ErrInvalidInput, name)
	}
	return nil
}

func validateOptionalPositive(name string, v *float64) error {
	if v != nil && *v <= 0 {
		return fmt.Errorf("%w: %s debe ser mayor a 0", ErrInvalidInput, name)
	}
	return nil
}

func validateOptionalPct(name string, v *float64, maxExclusive float64) error {
	if v != nil && (*v < 0 || *v >= maxExclusive) {
		return fmt.Errorf("%w: %s debe estar entre 0 y %.0f", ErrInvalidInput, name, maxExclusive-1)
	}
	return nil
}

func validateIngredients(items []RecipeIngredient) error {
	seen := make(map[int64]struct{}, len(items))
	for i := range items {
		if items[i].IngredienteID <= 0 {
			return fmt.Errorf("%w: ingrediente_id debe ser mayor a 0", ErrInvalidInput)
		}
		if items[i].Cantidad <= 0 {
			return fmt.Errorf("%w: cantidad del ingrediente %d debe ser mayor a 0", ErrInvalidInput, items[i].IngredienteID)
		}
		if _, dup := seen[items[i].IngredienteID]; dup {
			return fmt.Errorf("%w: ingrediente_id %d está duplicado", ErrInvalidInput, items[i].IngredienteID)
		}
		seen[items[i].IngredienteID] = struct{}{}
	}
	return nil
}

func validateSubRecipes(recipeID int64, items []RecipeSubRecipe) error {
	seen := make(map[int64]struct{}, len(items))
	for i := range items {
		if items[i].SubRecetaID <= 0 {
			return fmt.Errorf("%w: sub_receta_id debe ser mayor a 0", ErrInvalidInput)
		}
		if recipeID > 0 && items[i].SubRecetaID == recipeID {
			return ErrSelfReference
		}
		if items[i].Cantidad <= 0 {
			return fmt.Errorf("%w: cantidad de sub_receta %d debe ser mayor a 0", ErrInvalidInput, items[i].SubRecetaID)
		}
		if _, dup := seen[items[i].SubRecetaID]; dup {
			return fmt.Errorf("%w: sub_receta_id %d está duplicada", ErrInvalidInput, items[i].SubRecetaID)
		}
		seen[items[i].SubRecetaID] = struct{}{}
	}
	return nil
}

func validateSteps(steps []RecipeStep) error {
	seen := make(map[int]struct{}, len(steps))
	for i := range steps {
		if steps[i].Orden <= 0 {
			return fmt.Errorf("%w: orden del paso debe ser mayor a 0", ErrInvalidInput)
		}
		steps[i].Instruccion = strings.TrimSpace(steps[i].Instruccion)
		if steps[i].Instruccion == "" {
			return fmt.Errorf("%w: la instrucción del paso %d no puede estar vacía", ErrInvalidInput, steps[i].Orden)
		}
		if _, dup := seen[steps[i].Orden]; dup {
			return fmt.Errorf("%w: orden de paso %d está duplicado", ErrInvalidInput, steps[i].Orden)
		}
		seen[steps[i].Orden] = struct{}{}
	}
	return nil
}

func validateExtraCosts(items []RecipeExtraCost) error {
	for i := range items {
		items[i].Nombre = strings.TrimSpace(items[i].Nombre)
		if items[i].Nombre == "" {
			return fmt.Errorf("%w: el nombre del costo extra #%d es obligatorio", ErrInvalidInput, i+1)
		}
		items[i].Categoria = strings.ToLower(strings.TrimSpace(items[i].Categoria))
		if items[i].Categoria == "" {
			items[i].Categoria = "otro"
		}
		if !isValidExtraCategory(items[i].Categoria) {
			return fmt.Errorf("%w: categoría de costo extra '%s' inválida", ErrInvalidInput, items[i].Categoria)
		}
		if items[i].Monto < 0 {
			return fmt.Errorf("%w: el monto del costo extra '%s' no puede ser negativo", ErrInvalidInput, items[i].Nombre)
		}
		items[i].Notas = strings.TrimSpace(items[i].Notas)
	}
	return nil
}
