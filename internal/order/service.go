package order

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"DolceDelizia.RecipeBook/internal/execution"
)

type ExecutionStarter interface {
	Start(ctx context.Context, input execution.StartInput) (*execution.Execution, error)
}

type Service struct {
	repo     *Repository
	mediaDir string
	exec     ExecutionStarter
}

func NewService(repo *Repository, mediaDir string, execStarter ExecutionStarter) *Service {
	return &Service{
		repo:     repo,
		mediaDir: mediaDir,
		exec:     execStarter,
	}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*Order, error) {
	in.ClienteNombre = strings.TrimSpace(in.ClienteNombre)
	if in.ClienteNombre == "" {
		return nil, fmt.Errorf("%w: el nombre del cliente es obligatorio", ErrInvalidInput)
	}
	if in.Estado == "" {
		in.Estado = StatusCotizado
	}
	if !isValidStatus(in.Estado) {
		return nil, fmt.Errorf("%w: estado inválido '%s'", ErrInvalidInput, in.Estado)
	}
	if in.TipoEntrega == "" {
		in.TipoEntrega = DeliveryRecoge
	}
	if !isValidDelivery(in.TipoEntrega) {
		return nil, fmt.Errorf("%w: tipo_entrega debe ser 'recoge' o 'domicilio'", ErrInvalidInput)
	}
	if in.DescuentoCOP < 0 {
		return nil, fmt.Errorf("%w: descuento_cop no puede ser negativo", ErrInvalidInput)
	}

	normalizedItems, subtotal, costo, err := normalizeAndSumItems(in.Items)
	if err != nil {
		return nil, err
	}
	descuento := math.Round(in.DescuentoCOP)
	total := math.Max(0, subtotal-descuento)
	ganancia := total - costo

	var clienteID *int64
	if in.ClienteID != nil && *in.ClienteID > 0 {
		v := *in.ClienteID
		clienteID = &v
	}

	o := Order{
		ClienteID:           clienteID,
		ClienteNombre:       in.ClienteNombre,
		ClienteTelefono:     strings.TrimSpace(in.ClienteTelefono),
		Estado:              in.Estado,
		FechaEntrega:        strings.TrimSpace(in.FechaEntrega),
		HoraEntrega:         strings.TrimSpace(in.HoraEntrega),
		TipoEntrega:         in.TipoEntrega,
		DireccionEntrega:    strings.TrimSpace(in.DireccionEntrega),
		Tematica:            strings.TrimSpace(in.Tematica),
		Dedicatoria:         strings.TrimSpace(in.Dedicatoria),
		Notas:               strings.TrimSpace(in.Notas),
		SubtotalCOP:         subtotal,
		DescuentoCOP:        descuento,
		TotalCOP:            total,
		CostoEstimadoCOP:    costo,
		GananciaEstimadaCOP: ganancia,
		Items:               normalizedItems,
	}

	return s.repo.Create(ctx, o)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Order, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, params ListParams) ([]Order, error) {
	if params.Limit <= 0 || params.Limit > 200 {
		params.Limit = 100
	}
	if params.Offset < 0 {
		params.Offset = 0
	}
	params.Estado = strings.ToLower(strings.TrimSpace(params.Estado))
	if params.Estado != "" && !isValidStatus(Status(params.Estado)) {
		return nil, fmt.Errorf("%w: estado inválido '%s'", ErrInvalidInput, params.Estado)
	}
	return s.repo.List(ctx, params)
}

func (s *Service) Update(ctx context.Context, id int64, in UpdateInput) (*Order, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if in.ClearClienteID {
		current.ClienteID = nil
	} else if in.ClienteID != nil {
		if *in.ClienteID > 0 {
			v := *in.ClienteID
			current.ClienteID = &v
		} else {
			current.ClienteID = nil
		}
	}
	if in.ClienteNombre != nil {
		clean := strings.TrimSpace(*in.ClienteNombre)
		if clean == "" {
			return nil, fmt.Errorf("%w: el nombre del cliente no puede estar vacío", ErrInvalidInput)
		}
		current.ClienteNombre = clean
	}
	if in.ClienteTelefono != nil {
		current.ClienteTelefono = strings.TrimSpace(*in.ClienteTelefono)
	}
	if in.Estado != nil {
		if !isValidStatus(*in.Estado) {
			return nil, fmt.Errorf("%w: estado inválido '%s'", ErrInvalidInput, *in.Estado)
		}
		current.Estado = *in.Estado
	}
	if in.FechaEntrega != nil {
		current.FechaEntrega = strings.TrimSpace(*in.FechaEntrega)
	}
	if in.HoraEntrega != nil {
		current.HoraEntrega = strings.TrimSpace(*in.HoraEntrega)
	}
	if in.TipoEntrega != nil {
		if !isValidDelivery(*in.TipoEntrega) {
			return nil, fmt.Errorf("%w: tipo_entrega inválido", ErrInvalidInput)
		}
		current.TipoEntrega = *in.TipoEntrega
	}
	if in.DireccionEntrega != nil {
		current.DireccionEntrega = strings.TrimSpace(*in.DireccionEntrega)
	}
	if in.Tematica != nil {
		current.Tematica = strings.TrimSpace(*in.Tematica)
	}
	if in.Dedicatoria != nil {
		current.Dedicatoria = strings.TrimSpace(*in.Dedicatoria)
	}
	if in.Notas != nil {
		current.Notas = strings.TrimSpace(*in.Notas)
	}
	if in.DescuentoCOP != nil {
		if *in.DescuentoCOP < 0 {
			return nil, fmt.Errorf("%w: descuento_cop no puede ser negativo", ErrInvalidInput)
		}
		current.DescuentoCOP = math.Round(*in.DescuentoCOP)
	}

	replaceItems := false
	if in.Items != nil {
		normalized, subtotal, costo, err := normalizeAndSumItems(*in.Items)
		if err != nil {
			return nil, err
		}
		current.Items = normalized
		current.SubtotalCOP = subtotal
		current.CostoEstimadoCOP = costo
		replaceItems = true
	}

	current.TotalCOP = math.Max(0, current.SubtotalCOP-current.DescuentoCOP)
	current.GananciaEstimadaCOP = current.TotalCOP - current.CostoEstimadoCOP

	return s.repo.Update(ctx, *current, replaceItems)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	existing, _ := s.repo.GetByID(ctx, id)
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	if existing != nil && existing.ImagenReferenciaPath != "" && s.mediaDir != "" {
		_ = os.Remove(filepath.Join(s.mediaDir, filepath.Base(existing.ImagenReferenciaPath)))
	}
	return nil
}

func (s *Service) AddPayment(ctx context.Context, orderID int64, in AddPaymentInput) (*Order, error) {
	if orderID <= 0 {
		return nil, fmt.Errorf("%w: id de pedido inválido", ErrInvalidInput)
	}
	if _, err := s.repo.GetByID(ctx, orderID); err != nil {
		return nil, err
	}
	if in.MontoCOP <= 0 {
		return nil, fmt.Errorf("%w: monto_cop debe ser mayor a 0", ErrInvalidInput)
	}
	if in.Metodo == "" {
		in.Metodo = PaymentEfectivo
	}
	if !isValidPaymentMethod(in.Metodo) {
		return nil, fmt.Errorf("%w: método de pago inválido '%s'", ErrInvalidInput, in.Metodo)
	}
	in.MontoCOP = math.Round(in.MontoCOP)
	in.Referencia = strings.TrimSpace(in.Referencia)
	in.Notas = strings.TrimSpace(in.Notas)
	return s.repo.AddPayment(ctx, orderID, in)
}

func (s *Service) DeletePayment(ctx context.Context, orderID, paymentID int64) (*Order, error) {
	if orderID <= 0 || paymentID <= 0 {
		return nil, fmt.Errorf("%w: ids inválidos", ErrInvalidInput)
	}
	return s.repo.DeletePayment(ctx, orderID, paymentID)
}

func (s *Service) StartItemProduction(ctx context.Context, orderID, itemID int64) (*Order, error) {
	if orderID <= 0 || itemID <= 0 {
		return nil, fmt.Errorf("%w: ids inválidos", ErrInvalidInput)
	}
	if s.exec == nil {
		return nil, fmt.Errorf("servicio de producción no configurado")
	}

	ord, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	var target *OrderItem
	for i := range ord.Items {
		if ord.Items[i].ID == itemID {
			target = &ord.Items[i]
			break
		}
	}
	if target == nil {
		return nil, ErrNotFound
	}
	if target.Tipo != ItemTipoReceta || target.RecetaID == nil || *target.RecetaID <= 0 {
		return nil, fmt.Errorf("%w: solo se puede iniciar producción para ítems vinculados a una receta", ErrInvalidInput)
	}
	if target.EjecucionID != nil && *target.EjecucionID > 0 {
		return nil, ErrAlreadyInProduction
	}

	factor := target.Factor
	if factor <= 0 {
		factor = 1
	}

	ex, err := s.exec.Start(ctx, execution.StartInput{
		RecetaID: *target.RecetaID,
		Factor:   &factor,
		Notas:    fmt.Sprintf("Pedido %s · %s", ord.Codigo, ord.ClienteNombre),
	})
	if err != nil {
		return nil, fmt.Errorf("iniciando producción del pedido %s: %w", ord.Codigo, err)
	}

	advance := ord.Estado == StatusCotizado || ord.Estado == StatusConfirmado
	return s.repo.SetItemExecution(ctx, orderID, itemID, ex.ID, advance)
}

func (s *Service) SaveImage(ctx context.Context, id int64, data []byte) (*Order, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: imagen vacía", ErrInvalidInput)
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
		return nil, err
	}

	filename := fmt.Sprintf("order_%d_%d%s", id, time.Now().UnixNano(), ext)
	fullPath := filepath.Join(s.mediaDir, filename)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return nil, err
	}

	updated, err := s.repo.SetImagePath(ctx, id, filename)
	if err != nil {
		_ = os.Remove(fullPath)
		return nil, err
	}
	if existing.ImagenReferenciaPath != "" && existing.ImagenReferenciaPath != filename {
		_ = os.Remove(filepath.Join(s.mediaDir, filepath.Base(existing.ImagenReferenciaPath)))
	}
	return updated, nil
}

func (s *Service) DeleteImage(ctx context.Context, id int64) (*Order, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	updated, err := s.repo.SetImagePath(ctx, id, "")
	if err != nil {
		return nil, err
	}
	if existing.ImagenReferenciaPath != "" && s.mediaDir != "" {
		_ = os.Remove(filepath.Join(s.mediaDir, filepath.Base(existing.ImagenReferenciaPath)))
	}
	return updated, nil
}

func normalizeAndSumItems(items []OrderItem) ([]OrderItem, float64, float64, error) {
	if len(items) == 0 {
		return nil, 0, 0, fmt.Errorf("%w: el pedido debe tener al menos 1 ítem", ErrInvalidInput)
	}
	out := make([]OrderItem, 0, len(items))
	subtotalSum := 0.0
	costoSum := 0.0

	for i, it := range items {
		it.Nombre = strings.TrimSpace(it.Nombre)
		if it.Nombre == "" {
			return nil, 0, 0, fmt.Errorf("%w: el nombre del ítem #%d es obligatorio", ErrInvalidInput, i+1)
		}
		if it.Tipo == "" {
			if it.RecetaID != nil && *it.RecetaID > 0 {
				it.Tipo = ItemTipoReceta
			} else {
				it.Tipo = ItemTipoLibre
			}
		}
		if it.Tipo != ItemTipoReceta && it.Tipo != ItemTipoLibre {
			return nil, 0, 0, fmt.Errorf("%w: tipo de ítem inválido '%s'", ErrInvalidInput, it.Tipo)
		}
		if it.Tipo == ItemTipoReceta && (it.RecetaID == nil || *it.RecetaID <= 0) {
			return nil, 0, 0, fmt.Errorf("%w: ítem de tipo receta requiere receta_id", ErrInvalidInput)
		}
		if it.Cantidad <= 0 {
			it.Cantidad = 1
		}
		if it.Factor <= 0 {
			it.Factor = 1
		}
		if strings.TrimSpace(it.Unidad) == "" {
			it.Unidad = "ud"
		}
		if it.CostoOperativoCOP < 0 || it.PrecioUnitarioCOP < 0 || it.SubtotalCOP < 0 {
			return nil, 0, 0, fmt.Errorf("%w: precios y costos de ítems no pueden ser negativos", ErrInvalidInput)
		}
		if it.SubtotalCOP == 0 && it.PrecioUnitarioCOP > 0 {
			it.SubtotalCOP = math.Round(it.PrecioUnitarioCOP * it.Cantidad)
		} else {
			it.SubtotalCOP = math.Round(it.SubtotalCOP)
			if it.PrecioUnitarioCOP == 0 && it.Cantidad > 0 {
				it.PrecioUnitarioCOP = math.Round(it.SubtotalCOP / it.Cantidad)
			}
		}
		it.CostoOperativoCOP = math.Round(it.CostoOperativoCOP)
		it.Notas = strings.TrimSpace(it.Notas)

		subtotalSum += it.SubtotalCOP
		costoSum += it.CostoOperativoCOP
		out = append(out, it)
	}

	return out, math.Round(subtotalSum), math.Round(costoSum), nil
}

func isValidStatus(s Status) bool {
	switch s {
	case StatusCotizado, StatusConfirmado, StatusEnProduccion, StatusListo, StatusEntregado, StatusCancelado:
		return true
	default:
		return false
	}
}

func isValidDelivery(d DeliveryType) bool {
	return d == DeliveryRecoge || d == DeliveryDomicilio
}

func isValidPaymentMethod(m PaymentMethod) bool {
	switch m {
	case PaymentEfectivo, PaymentNequi, PaymentDaviplata, PaymentTransferencia, PaymentOtro:
		return true
	default:
		return false
	}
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
