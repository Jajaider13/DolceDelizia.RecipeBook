package photo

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
	Create(ctx context.Context, input CreateInput) (*Photo, error)
	GetByID(ctx context.Context, id int64) (*Photo, error)
	List(ctx context.Context, params ListParams) ([]Photo, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*Photo, error)
	Delete(ctx context.Context, id int64) error
}

type Service struct {
	repo     Store
	mediaDir string
}

func NewService(repo Store, mediaDir string) *Service {
	return &Service{repo: repo, mediaDir: mediaDir}
}

func (s *Service) Upload(ctx context.Context, titulo, descripcion string, recetaID *int64, data []byte) (*Photo, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: el archivo de imagen está vacío", ErrInvalidInput)
	}
	if s.mediaDir == "" {
		return nil, fmt.Errorf("directorio de imágenes no configurado")
	}
	if recetaID != nil && *recetaID <= 0 {
		return nil, fmt.Errorf("%w: receta_id debe ser mayor a 0", ErrInvalidInput)
	}

	ext, ok := imageExtension(http.DetectContentType(data))
	if !ok {
		return nil, fmt.Errorf("%w: formato de imagen no soportado (usa JPG, PNG o WebP)", ErrInvalidInput)
	}

	if err := os.MkdirAll(s.mediaDir, 0o755); err != nil {
		return nil, fmt.Errorf("creando carpeta de imágenes: %w", err)
	}

	filename := fmt.Sprintf("gallery_%d%s", time.Now().UnixNano(), ext)
	fullPath := filepath.Join(s.mediaDir, filename)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return nil, fmt.Errorf("guardando foto en disco: %w", err)
	}

	created, err := s.repo.Create(ctx, CreateInput{
		Titulo:      strings.TrimSpace(titulo),
		Descripcion: strings.TrimSpace(descripcion),
		RecetaID:    recetaID,
		ImagenPath:  filename,
	})
	if err != nil {
		_ = os.Remove(fullPath)
		return nil, err
	}

	return created, nil
}

func (s *Service) List(ctx context.Context, params ListParams) ([]Photo, error) {
	if params.Limit <= 0 || params.Limit > 200 {
		params.Limit = 100
	}
	if params.Offset < 0 {
		params.Offset = 0
	}
	return s.repo.List(ctx, params)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*Photo, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}
	if input.Titulo == nil && input.Descripcion == nil && input.RecetaID == nil && !input.ClearRecetaID {
		return nil, fmt.Errorf("%w: debes enviar al menos un campo para actualizar", ErrInvalidInput)
	}
	if input.Titulo != nil {
		clean := strings.TrimSpace(*input.Titulo)
		input.Titulo = &clean
	}
	if input.Descripcion != nil {
		clean := strings.TrimSpace(*input.Descripcion)
		input.Descripcion = &clean
	}
	if input.RecetaID != nil && *input.RecetaID <= 0 {
		return nil, fmt.Errorf("%w: receta_id debe ser mayor a 0", ErrInvalidInput)
	}
	return s.repo.Update(ctx, id, input)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id debe ser mayor a 0", ErrInvalidInput)
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	if existing.ImagenPath != "" && s.mediaDir != "" {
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
