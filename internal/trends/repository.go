package trends

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"DolceDelizia.RecipeBook/internal/database"
)

const timeLayout = "2006-01-02T15:04:05Z"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func parseNullTime(ns sql.NullString) *time.Time {
	if !ns.Valid || ns.String == "" {
		return nil
	}
	t, err := database.ParseTime(ns.String)
	if err != nil {
		return nil
	}
	return &t
}

// ---------- app_kv ----------

func (r *Repository) GetKV(ctx context.Context, key string) (string, bool, error) {
	var val string
	err := r.db.QueryRowContext(ctx, `SELECT valor FROM app_kv WHERE clave = ?1`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

func (r *Repository) SetKV(ctx context.Context, key, val string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO app_kv (clave, valor, updated_at)
		VALUES (?1, ?2, strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
		ON CONFLICT(clave) DO UPDATE SET valor = excluded.valor, updated_at = excluded.updated_at`, key, val)
	return err
}

// ---------- Fuentes ----------

const sourceSelect = `
	SELECT f.id, f.nombre, f.tipo, f.url, f.feed_url, f.categoria, f.idioma, f.activa,
	       f.ultimo_sync_at, f.ultimo_error, f.items_ultimo_sync, f.created_at,
	       (SELECT COUNT(*) FROM tendencias_items i WHERE i.fuente_id = f.id AND i.descartado = 0)
	FROM tendencias_fuentes f`

func scanSource(row rowScanner) (Source, error) {
	var s Source
	var activa int
	var lastSync sql.NullString
	var created string
	err := row.Scan(&s.ID, &s.Nombre, &s.Tipo, &s.URL, &s.FeedURL, &s.Categoria, &s.Idioma, &activa,
		&lastSync, &s.UltimoError, &s.ItemsUltimoSync, &created, &s.TotalItems)
	if err != nil {
		return s, err
	}
	s.Activa = activa != 0
	s.UltimoSyncAt = parseNullTime(lastSync)
	if t, err := database.ParseTime(created); err == nil {
		s.CreatedAt = t
	}
	return s, nil
}

func (r *Repository) ListSources(ctx context.Context) ([]Source, error) {
	rows, err := r.db.QueryContext(ctx, sourceSelect+` ORDER BY f.tipo ASC, f.nombre ASC`)
	if err != nil {
		return nil, fmt.Errorf("listando fuentes de tendencias: %w", err)
	}
	defer rows.Close()

	out := make([]Source, 0)
	for rows.Next() {
		s, err := scanSource(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando fuente: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repository) GetSource(ctx context.Context, id int64) (*Source, error) {
	s, err := scanSource(r.db.QueryRowContext(ctx, sourceSelect+` WHERE f.id = ?1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("obteniendo fuente %d: %w", id, err)
	}
	return &s, nil
}

func (r *Repository) CreateSource(ctx context.Context, in CreateSourceInput) (*Source, error) {
	activa := 1
	if in.Activa != nil && !*in.Activa {
		activa = 0
	}
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO tendencias_fuentes (nombre, tipo, url, categoria, idioma, activa)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6)`, in.Nombre, string(in.Tipo), in.URL, in.Categoria, in.Idioma, activa)
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, ErrAlreadyExists
		}
		return nil, fmt.Errorf("creando fuente: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetSource(ctx, id)
}

func (r *Repository) InsertSourceIfMissing(ctx context.Context, in CreateSourceInput) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO tendencias_fuentes (nombre, tipo, url, categoria, idioma, activa)
		VALUES (?1, ?2, ?3, ?4, ?5, 1)`, in.Nombre, string(in.Tipo), in.URL, in.Categoria, in.Idioma)
	return err
}

func (r *Repository) UpdateSource(ctx context.Context, id int64, in UpdateSourceInput) (*Source, error) {
	var sets []string
	var args []any
	add := func(col string, v any) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("%s = ?%d", col, len(args)))
	}
	if in.Nombre != nil {
		add("nombre", *in.Nombre)
	}
	if in.Categoria != nil {
		add("categoria", *in.Categoria)
	}
	if in.Idioma != nil {
		add("idioma", *in.Idioma)
	}
	if in.Activa != nil {
		v := 0
		if *in.Activa {
			v = 1
		}
		add("activa", v)
	}
	if len(sets) == 0 {
		return r.GetSource(ctx, id)
	}
	args = append(args, id)
	res, err := r.db.ExecContext(ctx,
		fmt.Sprintf(`UPDATE tendencias_fuentes SET %s WHERE id = ?%d`, strings.Join(sets, ", "), len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("actualizando fuente %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return r.GetSource(ctx, id)
}

func (r *Repository) SetSourceFeedURL(ctx context.Context, id int64, feedURL string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE tendencias_fuentes SET feed_url = ?1 WHERE id = ?2`, feedURL, id)
	return err
}

func (r *Repository) MarkSourceSynced(ctx context.Context, id int64, errMsg string, nuevos int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE tendencias_fuentes
		SET ultimo_sync_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now'), ultimo_error = ?1, items_ultimo_sync = ?2
		WHERE id = ?3`, errMsg, nuevos, id)
	return err
}

func (r *Repository) DeleteSource(ctx context.Context, id int64) ([]string, error) {
	paths, err := r.imagePaths(ctx, `SELECT imagen_path FROM tendencias_items WHERE fuente_id = ?1 AND imagen_path <> ''`, id)
	if err != nil {
		return nil, err
	}
	res, err := r.db.ExecContext(ctx, `DELETE FROM tendencias_fuentes WHERE id = ?1`, id)
	if err != nil {
		return nil, fmt.Errorf("eliminando fuente %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return paths, nil
}

func (r *Repository) DeleteNonPinterestSources(ctx context.Context) ([]string, error) {
	paths, err := r.imagePaths(ctx, `
		SELECT i.imagen_path
		FROM tendencias_items i
		JOIN tendencias_fuentes f ON f.id = i.fuente_id
		WHERE f.tipo <> 'pinterest' AND i.imagen_path <> ''`)
	if err != nil {
		return nil, err
	}
	if _, err := r.db.ExecContext(ctx, `DELETE FROM tendencias_fuentes WHERE tipo <> 'pinterest'`); err != nil {
		return nil, fmt.Errorf("eliminando fuentes no-Pinterest: %w", err)
	}
	return paths, nil
}

// ---------- Items ----------

const itemSelect = `
	SELECT i.id, i.fuente_id, f.nombre, f.tipo, f.url, i.url_origen, i.titulo, i.descripcion, i.autor,
	       i.tipo_contenido, i.categoria, i.etiquetas, i.imagen_remota, i.imagen_path, i.video_id,
	       i.ingredientes, i.pasos, i.tiempo_total_min, i.porciones, i.tiene_receta, i.guardado,
	       i.descartado, i.publicado_at, i.fetched_at
	FROM tendencias_items i
	JOIN tendencias_fuentes f ON f.id = i.fuente_id`

func scanItem(row rowScanner) (Item, error) {
	var it Item
	var tagsRaw, ingRaw, stepsRaw, fetched string
	var tieneReceta, guardado, descartado int
	var publicado sql.NullString

	err := row.Scan(&it.ID, &it.FuenteID, &it.FuenteNombre, &it.FuenteTipo, &it.FuenteURL, &it.URLOrigen,
		&it.Titulo, &it.Descripcion, &it.Autor, &it.TipoContenido, &it.Categoria, &tagsRaw,
		&it.ImagenRemota, &it.ImagenPath, &it.VideoID, &ingRaw, &stepsRaw, &it.TiempoTotalMin,
		&it.Porciones, &tieneReceta, &guardado, &descartado, &publicado, &fetched)
	if err != nil {
		return it, err
	}

	it.TieneReceta = tieneReceta != 0
	it.Guardado = guardado != 0
	it.Descartado = descartado != 0
	it.PublicadoAt = parseNullTime(publicado)
	if t, err := database.ParseTime(fetched); err == nil {
		it.FetchedAt = t
	}
	it.CategoriaLabel = CategoryLabel(it.Categoria)

	it.Etiquetas = decodeList(tagsRaw)
	it.Ingredientes = decodeList(ingRaw)
	it.Pasos = decodeList(stepsRaw)

	if it.ImagenPath != "" {
		it.ImagenURL = "/media/" + it.ImagenPath
		it.ImagenLocal = true
	} else {
		it.ImagenURL = it.ImagenRemota
	}
	return it, nil
}

func decodeList(raw string) []string {
	out := make([]string, 0)
	if raw == "" {
		return out
	}
	var parsed []string
	if err := json.Unmarshal([]byte(raw), &parsed); err == nil && parsed != nil {
		return parsed
	}
	return out
}

func encodeList(list []string) string {
	if list == nil {
		list = []string{}
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func (r *Repository) ItemExists(ctx context.Context, urlOrigen string) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tendencias_items WHERE url_origen = ?1`, urlOrigen).Scan(&n)
	return n > 0, err
}

func (r *Repository) InsertItem(ctx context.Context, it Item) (int64, bool, error) {
	var published any
	if it.PublicadoAt != nil {
		published = it.PublicadoAt.UTC().Format(timeLayout)
	}
	tieneReceta := 0
	if it.TieneReceta {
		tieneReceta = 1
	}

	res, err := r.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO tendencias_items (
			fuente_id, url_origen, titulo, descripcion, autor, tipo_contenido, categoria, etiquetas,
			imagen_remota, video_id, ingredientes, pasos, tiempo_total_min, porciones, tiene_receta, publicado_at
		) VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, ?12, ?13, ?14, ?15, ?16)`,
		it.FuenteID, it.URLOrigen, it.Titulo, it.Descripcion, it.Autor, it.TipoContenido, it.Categoria,
		encodeList(it.Etiquetas), it.ImagenRemota, it.VideoID, encodeList(it.Ingredientes),
		encodeList(it.Pasos), it.TiempoTotalMin, it.Porciones, tieneReceta, published)
	if err != nil {
		return 0, false, fmt.Errorf("insertando tendencia: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return 0, false, nil
	}
	id, err := res.LastInsertId()
	return id, err == nil, err
}

func (r *Repository) SetItemImage(ctx context.Context, id int64, filename string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE tendencias_items SET imagen_path = ?1 WHERE id = ?2`, filename, id)
	return err
}

func (r *Repository) GetItem(ctx context.Context, id int64) (*Item, error) {
	it, err := scanItem(r.db.QueryRowContext(ctx, itemSelect+` WHERE i.id = ?1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("obteniendo tendencia %d: %w", id, err)
	}
	return &it, nil
}

func (r *Repository) ListItems(ctx context.Context, p ListParams) ([]Item, error) {
	var conds []string
	var args []any
	add := func(cond string, vals ...any) {
		var b strings.Builder
		vi := 0
		for i := 0; i < len(cond); i++ {
			if cond[i] == '?' && vi < len(vals) {
				args = append(args, vals[vi])
				vi++
				fmt.Fprintf(&b, "?%d", len(args))
			} else {
				b.WriteByte(cond[i])
			}
		}
		conds = append(conds, b.String())
	}

	if !p.IncluirDescartados {
		conds = append(conds, "i.descartado = 0")
	}
	if p.Categoria != "" {
		add("(i.categoria = ? OR i.etiquetas LIKE ?)", p.Categoria, `%"`+p.Categoria+`"%`)
	}
	if p.Tipo != "" {
		add("f.tipo = ?", p.Tipo)
	}
	if p.FuenteID > 0 {
		add("i.fuente_id = ?", p.FuenteID)
	}
	if p.Guardado != nil {
		v := 0
		if *p.Guardado {
			v = 1
		}
		add("i.guardado = ?", v)
	}
	if p.SoloConReceta {
		conds = append(conds, "i.tiene_receta = 1")
	}
	if p.Query != "" {
		q := "%" + strings.ToLower(p.Query) + "%"
		add("(LOWER(i.titulo) LIKE ? OR LOWER(i.descripcion) LIKE ? OR LOWER(i.autor) LIKE ? OR LOWER(f.nombre) LIKE ?)", q, q, q, q)
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	args = append(args, p.Limit, p.Offset)
	query := fmt.Sprintf(`%s%s
		ORDER BY COALESCE(i.publicado_at, i.fetched_at) DESC, i.id DESC
		LIMIT ?%d OFFSET ?%d`, itemSelect, where, len(args)-1, len(args))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listando tendencias: %w", err)
	}
	defer rows.Close()

	out := make([]Item, 0, p.Limit)
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, fmt.Errorf("escaneando tendencia: %w", err)
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *Repository) UpdateItemFlags(ctx context.Context, id int64, guardado, descartado *bool) (*Item, error) {
	var sets []string
	var args []any
	if guardado != nil {
		v := 0
		if *guardado {
			v = 1
		}
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("guardado = ?%d", len(args)))
	}
	if descartado != nil {
		v := 0
		if *descartado {
			v = 1
		}
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("descartado = ?%d", len(args)))
	}
	if len(sets) == 0 {
		return r.GetItem(ctx, id)
	}
	args = append(args, id)
	res, err := r.db.ExecContext(ctx,
		fmt.Sprintf(`UPDATE tendencias_items SET %s WHERE id = ?%d`, strings.Join(sets, ", "), len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("actualizando tendencia %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return r.GetItem(ctx, id)
}

type itemStats struct {
	total, guardados, conReceta int
	byCategory                 map[string]int
}

func (r *Repository) Stats(ctx context.Context) (itemStats, error) {
	st := itemStats{byCategory: make(map[string]int)}
	rows, err := r.db.QueryContext(ctx, `
		SELECT categoria, etiquetas, guardado, tiene_receta
		FROM tendencias_items WHERE descartado = 0`)
	if err != nil {
		return st, err
	}
	defer rows.Close()

	for rows.Next() {
		var cat, tagsRaw string
		var guardado, receta int
		if err := rows.Scan(&cat, &tagsRaw, &guardado, &receta); err != nil {
			return st, err
		}
		st.total++
		if guardado != 0 {
			st.guardados++
		}
		if receta != 0 {
			st.conReceta++
		}
		seen := map[string]bool{cat: true}
		st.byCategory[cat]++
		for _, t := range decodeList(tagsRaw) {
			if !seen[t] {
				seen[t] = true
				st.byCategory[t]++
			}
		}
	}
	return st, rows.Err()
}

func (r *Repository) PruneOlderThan(ctx context.Context, cutoff time.Time) ([]string, error) {
	c := cutoff.UTC().Format(timeLayout)
	paths, err := r.imagePaths(ctx, `
		SELECT imagen_path FROM tendencias_items
		WHERE guardado = 0 AND fetched_at < ?1 AND imagen_path <> ''`, c)
	if err != nil {
		return nil, err
	}
	if _, err := r.db.ExecContext(ctx, `DELETE FROM tendencias_items WHERE guardado = 0 AND fetched_at < ?1`, c); err != nil {
		return nil, err
	}
	return paths, nil
}

func (r *Repository) ImageInUse(ctx context.Context, filename string) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tendencias_items WHERE imagen_path = ?1`, filename).Scan(&n)
	return n > 0, err
}

func (r *Repository) imagePaths(ctx context.Context, query string, args ...any) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
