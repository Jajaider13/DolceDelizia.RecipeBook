package trends

import (
	"errors"
	"time"
)

type SourceType string

const (
	SourcePinterest SourceType = "pinterest"
)

func (t SourceType) Valid() bool {
	return t == SourcePinterest
}

var (
	ErrInvalidInput  = errors.New("datos de tendencias inválidos")
	ErrNotFound      = errors.New("recurso de tendencias no encontrado")
	ErrAlreadyExists = errors.New("ya existe una fuente con esa URL")
	ErrSyncRunning   = errors.New("ya hay una actualización de tendencias en curso")
)

type Source struct {
	ID              int64      `json:"id"`
	Nombre          string     `json:"nombre"`
	Tipo            SourceType `json:"tipo"`
	URL             string     `json:"url"`
	FeedURL         string     `json:"feed_url,omitempty"`
	Categoria       string     `json:"categoria,omitempty"`
	Idioma          string     `json:"idioma,omitempty"`
	Activa          bool       `json:"activa"`
	UltimoSyncAt    *time.Time `json:"ultimo_sync_at,omitempty"`
	UltimoError     string     `json:"ultimo_error,omitempty"`
	ItemsUltimoSync int        `json:"items_ultimo_sync"`
	TotalItems      int        `json:"total_items"`
	CreatedAt       time.Time  `json:"created_at"`
}

type Item struct {
	ID             int64      `json:"id"`
	FuenteID       int64      `json:"fuente_id"`
	FuenteNombre   string     `json:"fuente_nombre"`
	FuenteTipo     SourceType `json:"fuente_tipo"`
	FuenteURL      string     `json:"fuente_url"`
	URLOrigen      string     `json:"url_origen"`
	Titulo         string     `json:"titulo"`
	Descripcion    string     `json:"descripcion,omitempty"`
	Autor          string     `json:"autor,omitempty"`
	TipoContenido  string     `json:"tipo_contenido"`
	Categoria      string     `json:"categoria"`
	CategoriaLabel string     `json:"categoria_label"`
	Etiquetas      []string   `json:"etiquetas"`
	ImagenURL      string     `json:"imagen_url,omitempty"`
	ImagenRemota   string     `json:"imagen_remota,omitempty"`
	ImagenLocal    bool       `json:"imagen_local"`
	ImagenPath     string     `json:"-"`
	VideoID        string     `json:"video_id,omitempty"`
	Ingredientes   []string   `json:"ingredientes"`
	Pasos          []string   `json:"pasos"`
	TiempoTotalMin int        `json:"tiempo_total_min,omitempty"`
	Porciones      string     `json:"porciones,omitempty"`
	TieneReceta    bool       `json:"tiene_receta"`
	Guardado       bool       `json:"guardado"`
	Descartado     bool       `json:"descartado"`
	PublicadoAt    *time.Time `json:"publicado_at,omitempty"`
	FetchedAt      time.Time  `json:"fetched_at"`
}

type ListParams struct {
	Query              string
	Categoria          string
	Tipo               string
	FuenteID           int64
	Guardado           *bool
	SoloConReceta      bool
	IncluirDescartados bool
	Limit              int
	Offset             int
}

type CreateSourceInput struct {
	Nombre    string
	Tipo      SourceType
	URL       string
	Categoria string
	Idioma    string
	Activa    *bool
}

type UpdateSourceInput struct {
	Nombre    *string
	Categoria *string
	Idioma    *string
	Activa    *bool
}

type CategoryCount struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
	Total int    `json:"total"`
}

type SyncResult struct {
	Trigger           string     `json:"trigger"`
	StartedAt         time.Time  `json:"started_at"`
	FinishedAt        *time.Time `json:"finished_at,omitempty"`
	Fuentes           int        `json:"fuentes"`
	FuentesConError   int        `json:"fuentes_con_error"`
	Nuevos            int        `json:"nuevos"`
	ImagenesGuardadas int        `json:"imagenes_guardadas"`
	RecetasExtraidas  int        `json:"recetas_extraidas"`
	Errores           []string   `json:"errores"`
}

type Status struct {
	Running        bool            `json:"running"`
	AutoSync       bool            `json:"auto_sync"`
	IntervalHoras  int             `json:"interval_horas"`
	LastSyncAt     *time.Time      `json:"last_sync_at,omitempty"`
	NextSyncAt     *time.Time      `json:"next_sync_at,omitempty"`
	LastResult     *SyncResult     `json:"last_result,omitempty"`
	TotalItems     int             `json:"total_items"`
	Guardados      int             `json:"guardados"`
	ConReceta      int             `json:"con_receta"`
	FuentesActivas int             `json:"fuentes_activas"`
	Categorias     []CategoryCount `json:"categorias"`
}
