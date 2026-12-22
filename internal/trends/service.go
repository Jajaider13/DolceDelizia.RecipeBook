package trends

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"DolceDelizia.RecipeBook/internal/upcoming"
)

const (
	kvSeeded        = "trends_seeded"
	kvPinterestOnly = "trends_pinterest_only_v1"
	kvLastSync      = "trends_last_sync_at"
	kvLastResult    = "trends_last_result"
)

type UpcomingCreator interface {
	Create(ctx context.Context, input upcoming.CreateInput) (*upcoming.Creation, error)
}

type Config struct {
	MediaDir           string
	AutoSync           bool
	Interval           time.Duration
	CheckEvery         time.Duration
	InitialDelay       time.Duration
	MaxItemsPerSource  int
	MaxEnrichPerSource int
	RetentionDays      int
	Concurrency        int
}

func DefaultConfig(mediaDir string) Config {
	return Config{
		MediaDir:           mediaDir,
		AutoSync:           true,
		Interval:           24 * time.Hour,
		CheckEvery:         30 * time.Minute,
		InitialDelay:       15 * time.Second,
		MaxItemsPerSource:  25,
		MaxEnrichPerSource: 8,
		RetentionDays:      120,
		Concurrency:        3,
	}
}

type Service struct {
	repo     *Repository
	fetcher  *Fetcher
	upcoming UpcomingCreator
	cfg      Config

	mu      sync.Mutex
	running bool
	last    *SyncResult

	bgCtx context.Context
	wg    sync.WaitGroup
}

func NewService(repo *Repository, fetcher *Fetcher, up UpcomingCreator, cfg Config) *Service {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 3
	}
	if cfg.MaxItemsPerSource <= 0 {
		cfg.MaxItemsPerSource = 25
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 24 * time.Hour
	}
	if cfg.CheckEvery <= 0 {
		cfg.CheckEvery = 30 * time.Minute
	}
	return &Service{repo: repo, fetcher: fetcher, upcoming: up, cfg: cfg, bgCtx: context.Background()}
}

// EnsureSeeded siembra las fuentes de Pinterest y migra bases previas eliminando blogs y YouTube.
func (s *Service) EnsureSeeded(ctx context.Context) error {
	if _, ok, err := s.repo.GetKV(ctx, kvPinterestOnly); err != nil {
		return err
	} else if !ok {
		paths, err := s.repo.DeleteNonPinterestSources(ctx)
		if err != nil {
			return err
		}
		s.removeOrphanImages(ctx, paths)

		for _, src := range defaultSources {
			if err := s.repo.InsertSourceIfMissing(ctx, src); err != nil {
				return fmt.Errorf("sembrando fuentes de Pinterest: %w", err)
			}
		}
		_ = s.repo.SetKV(ctx, kvSeeded, "1")
		return s.repo.SetKV(ctx, kvPinterestOnly, "1")
	}
	return nil
}

// Start lanza el programador diario en segundo plano, ligado al ciclo de vida de ctx.
func (s *Service) Start(ctx context.Context) {
	s.bgCtx = ctx
	if !s.cfg.AutoSync {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.runScheduler(ctx)
	}()
}

// Wait espera a que terminen el programador y las sincronizaciones en curso.
func (s *Service) Wait() {
	s.wg.Wait()
}

func (s *Service) runScheduler(ctx context.Context) {
	timer := time.NewTimer(s.cfg.InitialDelay)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}

		if s.isDue(ctx) {
			if _, err := s.Sync(ctx, "automatica", 0); err != nil && !errors.Is(err, ErrSyncRunning) {
				slog.Warn("sincronización automática de tendencias fallida", "error", err)
			}
		}
		timer.Reset(s.cfg.CheckEvery)
	}
}

func (s *Service) lastSyncAt(ctx context.Context) *time.Time {
	raw, ok, err := s.repo.GetKV(ctx, kvLastSync)
	if err != nil || !ok || raw == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil
	}
	return &t
}

func (s *Service) isDue(ctx context.Context) bool {
	last := s.lastSyncAt(ctx)
	return last == nil || time.Since(*last) >= s.cfg.Interval
}

func (s *Service) begin() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return false
	}
	s.running = true
	return true
}

func (s *Service) end(res *SyncResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = false
	if res != nil {
		s.last = res
	}
}

// Sync ejecuta la actualización de forma síncrona.
func (s *Service) Sync(ctx context.Context, trigger string, onlySourceID int64) (*SyncResult, error) {
	if !s.begin() {
		return nil, ErrSyncRunning
	}
	return s.run(ctx, trigger, onlySourceID)
}

// TriggerAsync inicia una actualización en segundo plano.
func (s *Service) TriggerAsync(trigger string, onlySourceID int64) error {
	if !s.begin() {
		return ErrSyncRunning
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		if _, err := s.run(s.bgCtx, trigger, onlySourceID); err != nil {
			slog.Warn("sincronización de tendencias fallida", "error", err)
		}
	}()
	return nil
}

func (s *Service) run(ctx context.Context, trigger string, onlySourceID int64) (res *SyncResult, err error) {
	res = &SyncResult{Trigger: trigger, StartedAt: time.Now().UTC(), Errores: []string{}}
	defer func() {
		if err != nil {
			s.end(nil)
			return
		}
		s.end(res)
	}()

	var sources []Source
	if onlySourceID > 0 {
		src, gerr := s.repo.GetSource(ctx, onlySourceID)
		if gerr != nil {
			return nil, gerr
		}
		sources = []Source{*src}
	} else {
		all, lerr := s.repo.ListSources(ctx)
		if lerr != nil {
			return nil, lerr
		}
		for _, src := range all {
			if src.Activa {
				sources = append(sources, src)
			}
		}
	}
	res.Fuentes = len(sources)

	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, s.cfg.Concurrency)

	for _, src := range sources {
		wg.Add(1)
		go func(src Source) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()

			st, serr := s.syncSource(ctx, src)

			mu.Lock()
			defer mu.Unlock()
			res.Nuevos += st.nuevos
			res.ImagenesGuardadas += st.imagenes
			res.RecetasExtraidas += st.recetas
			if serr != nil {
				res.FuentesConError++
				if len(res.Errores) < 25 {
					res.Errores = append(res.Errores, fmt.Sprintf("%s (%s): %v", src.Nombre, src.Tipo, serr))
				}
			}
		}(src)
	}
	wg.Wait()

	if onlySourceID == 0 && ctx.Err() == nil {
		s.prune(ctx)
	}

	finished := time.Now().UTC()
	res.FinishedAt = &finished

	if ctx.Err() == nil {
		if onlySourceID == 0 {
			_ = s.repo.SetKV(ctx, kvLastSync, finished.Format(time.RFC3339))
		}
		if raw, merr := json.Marshal(res); merr == nil {
			_ = s.repo.SetKV(ctx, kvLastResult, string(raw))
		}
	}

	slog.Info("tendencias actualizadas",
		"trigger", trigger, "fuentes", res.Fuentes, "nuevos", res.Nuevos,
		"imagenes", res.ImagenesGuardadas, "recetas", res.RecetasExtraidas, "errores", res.FuentesConError)
	return res, nil
}

type sourceStats struct {
	nuevos, imagenes, recetas int
}

func (s *Service) syncSource(ctx context.Context, src Source) (sourceStats, error) {
	var st sourceStats
	err := s.doSyncSource(ctx, src, &st)
	msg := ""
	if err != nil {
		msg = truncateRunes(err.Error(), 300)
	}
	if ctx.Err() == nil {
		_ = s.repo.MarkSourceSynced(ctx, src.ID, msg, st.nuevos)
	}
	return st, err
}

func (s *Service) doSyncSource(ctx context.Context, src Source, st *sourceStats) error {
	feedURL := src.FeedURL
	if feedURL == "" {
		resolved, err := s.fetcher.ResolveFeedURL(ctx, src.Tipo, src.URL)
		if err != nil {
			return err
		}
		feedURL = resolved
		_ = s.repo.SetSourceFeedURL(ctx, src.ID, feedURL)
	}

	body, _, err := s.fetcher.Get(ctx, feedURL, maxFeedBytes, true)
	if err != nil {
		return fmt.Errorf("descargando feed de Pinterest: %w", err)
	}

	_, entries, err := ParseFeed(body)
	if err != nil {
		return fmt.Errorf("leyendo feed de Pinterest: %w", err)
	}
	if len(entries) > s.cfg.MaxItemsPerSource {
		entries = entries[:s.cfg.MaxItemsPerSource]
	}

	for _, e := range entries {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		link := resolveRef(feedURL, e.Link)
		title := strings.TrimSpace(e.Title)
		if link == "" || title == "" {
			continue
		}
		exists, err := s.repo.ItemExists(ctx, link)
		if err != nil {
			return err
		}
		if exists {
			continue
		}

		imgURL := resolveRef(link, e.ImageURL)
		item := Item{
			FuenteID:      src.ID,
			URLOrigen:     link,
			Titulo:        truncateRunes(title, 250),
			Descripcion:   e.Description,
			Autor:         e.Author,
			TipoContenido: "pin",
			ImagenRemota:  imgURL,
			PublicadoAt:   e.Published,
			Ingredientes:  []string{},
			Pasos:         []string{},
		}

		classifyTexts := []string{title, e.Description}
		classifyTexts = append(classifyTexts, e.Categories...)

		primary, tags := Classify(classifyTexts...)
		if primary == otrosSlug && src.Categoria != "" {
			primary = src.Categoria
		}
		if src.Categoria != "" {
			tags = appendUnique(tags, src.Categoria)
		}
		item.Categoria = primary
		item.Etiquetas = tags

		id, inserted, err := s.repo.InsertItem(ctx, item)
		if err != nil {
			return err
		}
		if !inserted {
			continue
		}
		st.nuevos++

		if imgURL != "" && s.cfg.MediaDir != "" {
			fname, ierr := s.downloadPinImage(ctx, imgURL)
			if ierr == nil {
				if uerr := s.repo.SetItemImage(ctx, id, fname); uerr == nil {
					st.imagenes++
				}
			}
		}
	}
	return nil
}

// downloadPinImage intenta mejorar miniaturas de 236x de Pinterest a 736x para mayor nitidez.
func (s *Service) downloadPinImage(ctx context.Context, rawURL string) (string, error) {
	if strings.Contains(rawURL, "pinimg.com/236x/") {
		hiRes := strings.Replace(rawURL, "pinimg.com/236x/", "pinimg.com/736x/", 1)
		if fname, err := s.fetcher.DownloadImage(ctx, hiRes, s.cfg.MediaDir); err == nil {
			return fname, nil
		}
	}
	return s.fetcher.DownloadImage(ctx, rawURL, s.cfg.MediaDir)
}

func (s *Service) prune(ctx context.Context) {
	if s.cfg.RetentionDays <= 0 {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -s.cfg.RetentionDays)
	paths, err := s.repo.PruneOlderThan(ctx, cutoff)
	if err != nil {
		slog.Warn("limpiando tendencias antiguas", "error", err)
		return
	}
	s.removeOrphanImages(ctx, paths)
}

func (s *Service) removeOrphanImages(ctx context.Context, paths []string) {
	if s.cfg.MediaDir == "" {
		return
	}
	for _, p := range paths {
		name := filepath.Base(p)
		if name == "" || name == "." {
			continue
		}
		if inUse, err := s.repo.ImageInUse(ctx, name); err == nil && !inUse {
			_ = os.Remove(filepath.Join(s.cfg.MediaDir, name))
		}
	}
}

// ---------- Consultas ----------

func (s *Service) Status(ctx context.Context) (*Status, error) {
	s.mu.Lock()
	running := s.running
	last := s.last
	s.mu.Unlock()

	if last == nil {
		if raw, ok, err := s.repo.GetKV(ctx, kvLastResult); err == nil && ok {
			var parsed SyncResult
			if json.Unmarshal([]byte(raw), &parsed) == nil {
				last = &parsed
			}
		}
	}

	stats, err := s.repo.Stats(ctx)
	if err != nil {
		return nil, err
	}
	sources, err := s.repo.ListSources(ctx)
	if err != nil {
		return nil, err
	}
	active := 0
	for _, src := range sources {
		if src.Activa {
			active++
		}
	}

	cats := make([]CategoryCount, 0, len(categoryDefs)+1)
	for _, c := range AllCategories() {
		cats = append(cats, CategoryCount{Slug: c.Slug, Label: c.Label, Total: stats.byCategory[c.Slug]})
	}

	st := &Status{
		Running:        running,
		AutoSync:       s.cfg.AutoSync,
		IntervalHoras:  int(s.cfg.Interval.Hours()),
		LastSyncAt:     s.lastSyncAt(ctx),
		LastResult:     last,
		TotalItems:     stats.total,
		Guardados:      stats.guardados,
		ConReceta:      stats.conReceta,
		FuentesActivas: active,
		Categorias:     cats,
	}
	if s.cfg.AutoSync && st.LastSyncAt != nil {
		next := st.LastSyncAt.Add(s.cfg.Interval)
		st.NextSyncAt = &next
	}
	return st, nil
}

func (s *Service) ListItems(ctx context.Context, p ListParams) ([]Item, bool, error) {
	if p.Limit <= 0 || p.Limit > 200 {
		p.Limit = 60
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
	p.Query = strings.TrimSpace(p.Query)
	p.Categoria = strings.TrimSpace(p.Categoria)
	p.Tipo = strings.TrimSpace(p.Tipo)

	requested := p.Limit
	p.Limit = requested + 1
	items, err := s.repo.ListItems(ctx, p)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(items) > requested
	if hasMore {
		items = items[:requested]
	}
	return items, hasMore, nil
}

func (s *Service) UpdateItem(ctx context.Context, id int64, guardado, descartado *bool) (*Item, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	if guardado == nil && descartado == nil {
		return nil, fmt.Errorf("%w: envía 'guardado' o 'descartado'", ErrInvalidInput)
	}
	return s.repo.UpdateItemFlags(ctx, id, guardado, descartado)
}

func (s *Service) ToUpcoming(ctx context.Context, id int64) (*upcoming.Creation, error) {
	if s.upcoming == nil {
		return nil, errors.New("módulo de próximas creaciones no disponible")
	}
	item, err := s.repo.GetItem(ctx, id)
	if err != nil {
		return nil, err
	}

	var desc strings.Builder
	if item.Descripcion != "" {
		desc.WriteString(truncateRunes(item.Descripcion, 400))
		desc.WriteString("\n\n")
	}

	desc.WriteString("Fuente: " + item.FuenteNombre + "\n" + item.URLOrigen)

	tags := []string{"tendencia", CategoryLabel(item.Categoria), string(item.FuenteTipo)}
	created, err := s.upcoming.Create(ctx, upcoming.CreateInput{
		Titulo:      item.Titulo,
		Descripcion: desc.String(),
		Estado:      upcoming.StatusIdea,
		Etiquetas:   tags,
	})
	if err != nil {
		return nil, err
	}

	saved := true
	_, _ = s.repo.UpdateItemFlags(ctx, id, &saved, nil)
	return created, nil
}

// ---------- Fuentes ----------

func (s *Service) ListSources(ctx context.Context) ([]Source, error) {
	return s.repo.ListSources(ctx)
}

func normalizeSourceURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("%w: la URL es obligatoria", ErrInvalidInput)
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("%w: URL inválida", ErrInvalidInput)
	}
	return u.String(), nil
}

func (s *Service) CreateSource(ctx context.Context, in CreateSourceInput) (*Source, error) {
	rawTipo := strings.ToLower(strings.TrimSpace(string(in.Tipo)))
	if rawTipo == "" {
		in.Tipo = SourcePinterest
	} else {
		in.Tipo = SourceType(rawTipo)
	}
	if !in.Tipo.Valid() {
		return nil, fmt.Errorf("%w: solo se admiten fuentes de Pinterest ('pinterest')", ErrInvalidInput)
	}
	normalized, err := normalizeSourceURL(in.URL)
	if err != nil {
		return nil, err
	}
	in.URL = normalized

	in.Categoria = strings.ToLower(strings.TrimSpace(in.Categoria))
	if in.Categoria != "" && !IsValidCategory(in.Categoria) {
		return nil, fmt.Errorf("%w: categoría desconocida", ErrInvalidInput)
	}
	in.Idioma = strings.ToLower(strings.TrimSpace(in.Idioma))
	in.Nombre = strings.TrimSpace(in.Nombre)
	if in.Nombre == "" {
		u, _ := url.Parse(in.URL)
		segs := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(segs) >= 2 && segs[1] != "" {
			in.Nombre = segs[0] + " · " + strings.TrimSuffix(segs[1], ".rss")
		} else if len(segs) >= 1 && segs[0] != "" {
			in.Nombre = segs[0]
		} else {
			in.Nombre = strings.TrimPrefix(u.Host, "www.")
		}
	}
	return s.repo.CreateSource(ctx, in)
}

func (s *Service) UpdateSource(ctx context.Context, id int64, in UpdateSourceInput) (*Source, error) {
	if in.Nombre != nil {
		clean := strings.TrimSpace(*in.Nombre)
		if clean == "" {
			return nil, fmt.Errorf("%w: el nombre no puede estar vacío", ErrInvalidInput)
		}
		in.Nombre = &clean
	}
	if in.Categoria != nil {
		clean := strings.ToLower(strings.TrimSpace(*in.Categoria))
		if clean != "" && !IsValidCategory(clean) {
			return nil, fmt.Errorf("%w: categoría desconocida", ErrInvalidInput)
		}
		in.Categoria = &clean
	}
	if in.Idioma != nil {
		clean := strings.ToLower(strings.TrimSpace(*in.Idioma))
		in.Idioma = &clean
	}
	return s.repo.UpdateSource(ctx, id, in)
}

func (s *Service) DeleteSource(ctx context.Context, id int64) error {
	paths, err := s.repo.DeleteSource(ctx, id)
	if err != nil {
		return err
	}
	s.removeOrphanImages(ctx, paths)
	return nil
}
