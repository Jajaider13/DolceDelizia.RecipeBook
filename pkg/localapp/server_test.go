package localapp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"DolceDelizia.RecipeBook/pkg/localapp"
)

func TestFullLocalLifecycleWithImages(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	srv, err := localapp.Start(ctx, localapp.Options{
		DataDir:               tmpDir,
		Addr:                  "127.0.0.1:0",
		ReleaseMode:           true,
		DisableTrendsAutoSync: true,
	})
	if err != nil {
		t.Fatalf("Start falló: %v", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			t.Errorf("Shutdown falló: %v", err)
		}
	}()

	client := &http.Client{Timeout: 5 * time.Second}
	api := srv.BaseURL() + "/api/v1"

	// 1. Health check
	resp, err := client.Get(srv.BaseURL() + "/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health falló: err=%v status=%v", err, resp)
	}
	resp.Body.Close()

	// 2. Crear ingrediente
	ingResp := doJSON[struct {
		ID         int64  `json:"id"`
		Nombre     string `json:"nombre"`
		UnidadBase string `json:"unidad_base"`
	}](t, client, http.MethodPost, api+"/ingredients", map[string]any{
		"nombre":      "Harina de fuerza",
		"unidad_base": "g",
	}, http.StatusCreated)
	if ingResp.ID == 0 {
		t.Fatalf("esperaba ID de ingrediente > 0")
	}

	// 3. Crear receta
	recResp := doJSON[struct {
		ID        int64  `json:"id"`
		Nombre    string `json:"nombre"`
		ImagenURL string `json:"imagen_url"`
	}](t, client, http.MethodPost, api+"/recipes", map[string]any{
		"nombre":             "Torta de Chocolate",
		"descripcion":        "Esponjosa",
		"clasificacion":      "pasteleria",
		"rendimiento_base":   8,
		"unidad_rendimiento": "porciones",
		"ingredientes": []map[string]any{
			{"ingrediente_id": ingResp.ID, "cantidad": 250, "unidad": "g"},
		},
		"pasos": []map[string]any{
			{"orden": 1, "instruccion": "Mezclar todo"},
		},
	}, http.StatusCreated)
	if recResp.ID == 0 {
		t.Fatalf("esperaba ID de receta > 0")
	}

	// 4. Subir imagen PNG real
	pngBytes := makeTestPNG(t)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("image", "torta.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(pngBytes); err != nil {
		t.Fatal(err)
	}
	mw.Close()

	req, err := http.NewRequest(http.MethodPost, api+"/recipes/"+strconv.FormatInt(recResp.ID, 10)+"/image", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	imgHTTPResp, err := client.Do(req)
	if err != nil {
		t.Fatalf("upload image falló: %v", err)
	}
	defer imgHTTPResp.Body.Close()
	if imgHTTPResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(imgHTTPResp.Body)
		t.Fatalf("upload image status=%d body=%s", imgHTTPResp.StatusCode, string(b))
	}
	var updatedRec struct {
		ImagenURL string `json:"imagen_url"`
	}
	if err := json.NewDecoder(imgHTTPResp.Body).Decode(&updatedRec); err != nil {
		t.Fatal(err)
	}
	if updatedRec.ImagenURL == "" {
		t.Fatalf("esperaba imagen_url no vacío tras subir imagen")
	}

	// 5. Servir la imagen desde /media/:filename
	mediaResp, err := client.Get(srv.BaseURL() + updatedRec.ImagenURL)
	if err != nil || mediaResp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s falló: err=%v status=%v", updatedRec.ImagenURL, err, mediaResp)
	}
	gotBytes, _ := io.ReadAll(mediaResp.Body)
	mediaResp.Body.Close()
	if !bytes.Equal(gotBytes, pngBytes) {
		t.Fatalf("los bytes servidos de la imagen no coinciden")
	}

	// 6. Escalar receta
	scaled := doJSON[struct {
		Factor              float64 `json:"factor"`
		RendimientoEsperado float64 `json:"rendimiento_esperado"`
	}](t, client, http.MethodPost, api+"/recipes/"+strconv.FormatInt(recResp.ID, 10)+"/scale", map[string]any{
		"target_yield": 16,
	}, http.StatusOK)
	if scaled.Factor != 2 {
		t.Fatalf("esperaba factor 2, obtuve %v", scaled.Factor)
	}

	// 7. Iniciar y cerrar ejecución
	ex := doJSON[struct {
		ID     int64  `json:"id"`
		Estado string `json:"estado"`
	}](t, client, http.MethodPost, api+"/recipes/"+strconv.FormatInt(recResp.ID, 10)+"/executions", map[string]any{
		"factor": 1.5,
		"notas":  "tanda de prueba",
	}, http.StatusCreated)
	if ex.Estado != "in_progress" {
		t.Fatalf("esperaba in_progress, obtuve %s", ex.Estado)
	}

	done := doJSON[struct {
		Estado      string   `json:"estado"`
		VarianzaPct *float64 `json:"varianza_pct"`
	}](t, client, http.MethodPatch, api+"/executions/"+strconv.FormatInt(ex.ID, 10), map[string]any{
		"estado":           "completed",
		"rendimiento_real": 12,
	}, http.StatusOK)
	if done.Estado != "completed" || done.VarianzaPct == nil {
		t.Fatalf("esperaba ejecución completada con varianza, obtuve %+v", done)
	}

	// 8. Borrar imagen y comprobar limpieza en disco
	imageFilename := filepath.Base(updatedRec.ImagenURL)
	imageFullPath := filepath.Join(srv.ImagesDir(), imageFilename)
	if _, err := os.Stat(imageFullPath); err != nil {
		t.Fatalf("la imagen debería existir en disco: %v", err)
	}

	delImgReq, _ := http.NewRequest(http.MethodDelete, api+"/recipes/"+strconv.FormatInt(recResp.ID, 10)+"/image", nil)
	delImgResp, err := client.Do(delImgReq)
	if err != nil || delImgResp.StatusCode != http.StatusOK {
		t.Fatalf("DELETE image falló: err=%v status=%v", err, delImgResp)
	}
	delImgResp.Body.Close()

	if _, err := os.Stat(imageFullPath); !os.IsNotExist(err) {
		t.Fatalf("la imagen debería haberse eliminado del disco")
	}
}

func makeTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 166, G: 127, B: 216, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func doJSON[T any](t *testing.T, c *http.Client, method, url string, payload any, wantStatus int) T {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(method, url, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("%s %s falló: %v", method, url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("%s %s status=%d want=%d body=%s", method, url, resp.StatusCode, wantStatus, string(b))
	}
	var out T
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decodificando respuesta de %s %s: %v", method, url, err)
	}
	return out
}

func TestProductModulesLifecycle(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	srv, err := localapp.Start(ctx, localapp.Options{
		DataDir:               tmpDir,
		Addr:                  "127.0.0.1:0",
		ReleaseMode:           true,
		DisableTrendsAutoSync: true,
	})
	if err != nil {
		t.Fatalf("Start falló: %v", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			t.Errorf("Shutdown falló: %v", err)
		}
	}()

	client := &http.Client{Timeout: 5 * time.Second}
	api := srv.BaseURL() + "/api/v1"

	// Crear ingrediente y receta base
	ing := doJSON[struct {
		ID int64 `json:"id"`
	}](t, client, http.MethodPost, api+"/ingredients", map[string]any{
		"nombre":      "Leche condensada",
		"unidad_base": "g",
	}, http.StatusCreated)

	rec := doJSON[struct {
		ID         int64 `json:"id"`
		EsFavorita bool  `json:"es_favorita"`
	}](t, client, http.MethodPost, api+"/recipes", map[string]any{
		"nombre":             "Smoothie Oreo",
		"clasificacion":      "pasteleria",
		"rendimiento_base":   2,
		"unidad_rendimiento": "porciones",
	}, http.StatusCreated)
	if rec.EsFavorita {
		t.Fatalf("esperaba es_favorita=false por defecto")
	}

	// 1. Favoritos en recetas
	favRec := doJSON[struct {
		ID         int64 `json:"id"`
		EsFavorita bool  `json:"es_favorita"`
	}](t, client, http.MethodPatch, api+"/recipes/"+strconv.FormatInt(rec.ID, 10)+"/favorite", map[string]any{
		"es_favorita": true,
	}, http.StatusOK)
	if !favRec.EsFavorita {
		t.Fatalf("esperaba es_favorita=true")
	}

	favList := doJSON[struct {
		Data []struct {
			ID         int64 `json:"id"`
			EsFavorita bool  `json:"es_favorita"`
		} `json:"data"`
	}](t, client, http.MethodGet, api+"/recipes?favorita=true", nil, http.StatusOK)
	if len(favList.Data) != 1 || favList.Data[0].ID != rec.ID {
		t.Fatalf("esperaba 1 receta favorita, obtuve %+v", favList.Data)
	}

	// 2. Mi Despensa
	pantryItem := doJSON[struct {
		ID                int64   `json:"id"`
		IngredienteNombre string  `json:"ingrediente_nombre"`
		Cantidad          float64 `json:"cantidad"`
		EnStock           bool    `json:"en_stock"`
		StockBajo         bool    `json:"stock_bajo"`
	}](t, client, http.MethodPost, api+"/pantry", map[string]any{
		"ingrediente_id": ing.ID,
		"nombre":         "Leche condensada",
		"categoria":      "lacteos",
		"cantidad":       2,
		"unidad":         "lata",
		"punto_reorden":  1,
	}, http.StatusCreated)
	if !pantryItem.EnStock || pantryItem.StockBajo || pantryItem.IngredienteNombre != "Leche condensada" {
		t.Fatalf("estado inicial de despensa inesperado: %+v", pantryItem)
	}

	adjusted := doJSON[struct {
		Cantidad  float64 `json:"cantidad"`
		EnStock   bool    `json:"en_stock"`
		StockBajo bool    `json:"stock_bajo"`
	}](t, client, http.MethodPatch, api+"/pantry/"+strconv.FormatInt(pantryItem.ID, 10)+"/adjust", map[string]any{
		"delta": -1,
	}, http.StatusOK)
	if adjusted.Cantidad != 1 || !adjusted.EnStock || !adjusted.StockBajo {
		t.Fatalf("ajuste a stock bajo inesperado: %+v", adjusted)
	}

	clamped := doJSON[struct {
		Cantidad float64 `json:"cantidad"`
		EnStock  bool    `json:"en_stock"`
	}](t, client, http.MethodPatch, api+"/pantry/"+strconv.FormatInt(pantryItem.ID, 10)+"/adjust", map[string]any{
		"delta": -5,
	}, http.StatusOK)
	if clamped.Cantidad != 0 || clamped.EnStock {
		t.Fatalf("esperaba clamp a 0 y en_stock=false, obtuve %+v", clamped)
	}

	// 3. Mis Notas (orden fijada primero)
	noteNormal := doJSON[struct {
		ID     int64 `json:"id"`
		Fijada bool  `json:"fijada"`
	}](t, client, http.MethodPost, api+"/notes", map[string]any{
		"titulo":    "Nota normal",
		"contenido": "Probar con vainilla",
		"etiqueta":  "Idea",
	}, http.StatusCreated)

	notePinned := doJSON[struct {
		ID           int64  `json:"id"`
		RecetaNombre string `json:"receta_nombre"`
		Fijada       bool   `json:"fijada"`
	}](t, client, http.MethodPost, api+"/notes", map[string]any{
		"titulo":    "Truco de temperatura",
		"contenido": "Enfriar el bowl 15 min",
		"etiqueta":  "Truco",
		"receta_id": rec.ID,
		"fijada":    true,
	}, http.StatusCreated)
	if !notePinned.Fijada || notePinned.RecetaNombre != "Smoothie Oreo" {
		t.Fatalf("nota fijada inesperada: %+v", notePinned)
	}

	notesList := doJSON[struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}](t, client, http.MethodGet, api+"/notes", nil, http.StatusOK)
	if len(notesList.Data) != 2 || notesList.Data[0].ID != notePinned.ID || notesList.Data[1].ID != noteNormal.ID {
		t.Fatalf("orden de notas inesperado: %+v", notesList.Data)
	}

	// 4. Próximas Creaciones
	upcomingItem := doJSON[struct {
		ID        int64    `json:"id"`
		Estado    string   `json:"estado"`
		Etiquetas []string `json:"etiquetas"`
	}](t, client, http.MethodPost, api+"/upcoming", map[string]any{
		"titulo":         "Postres para Navidad",
		"descripcion":    "Cajas surtidas",
		"fecha_objetivo": "2026-12-24",
		"estado":         "planificado",
		"receta_id":      rec.ID,
		"etiquetas":      []string{"navidad", "chocolate", "navidad"},
	}, http.StatusCreated)
	if upcomingItem.Estado != "planificado" || len(upcomingItem.Etiquetas) != 2 {
		t.Fatalf("próxima creación inesperada: %+v", upcomingItem)
	}

	upcomingUpdated := doJSON[struct {
		Estado string `json:"estado"`
	}](t, client, http.MethodPatch, api+"/upcoming/"+strconv.FormatInt(upcomingItem.ID, 10), map[string]any{
		"estado": "en_proceso",
	}, http.StatusOK)
	if upcomingUpdated.Estado != "en_proceso" {
		t.Fatalf("esperaba estado en_proceso, obtuve %+v", upcomingUpdated)
	}

	// 5. Mis Fotos (upload, serve, patch, delete + disk cleanup)
	pngBytes := makeTestPNG(t)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("image", "creacion.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(pngBytes); err != nil {
		t.Fatal(err)
	}
	_ = mw.WriteField("titulo", "Smoothie terminado")
	_ = mw.WriteField("descripcion", "Con crema batida")
	_ = mw.WriteField("receta_id", strconv.FormatInt(rec.ID, 10))
	mw.Close()

	req, err := http.NewRequest(http.MethodPost, api+"/photos", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	photoResp, err := client.Do(req)
	if err != nil {
		t.Fatalf("POST /photos falló: %v", err)
	}
	defer photoResp.Body.Close()
	if photoResp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(photoResp.Body)
		t.Fatalf("POST /photos status=%d body=%s", photoResp.StatusCode, string(b))
	}
	var uploadedPhoto struct {
		ID           int64  `json:"id"`
		Titulo       string `json:"titulo"`
		ImagenURL    string `json:"imagen_url"`
		RecetaNombre string `json:"receta_nombre"`
	}
	if err := json.NewDecoder(photoResp.Body).Decode(&uploadedPhoto); err != nil {
		t.Fatal(err)
	}
	if uploadedPhoto.ID == 0 || uploadedPhoto.ImagenURL == "" || uploadedPhoto.RecetaNombre != "Smoothie Oreo" {
		t.Fatalf("foto subida inesperada: %+v", uploadedPhoto)
	}

	mediaResp, err := client.Get(srv.BaseURL() + uploadedPhoto.ImagenURL)
	if err != nil || mediaResp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s falló: err=%v status=%v", uploadedPhoto.ImagenURL, err, mediaResp)
	}
	mediaResp.Body.Close()

	patchedPhoto := doJSON[struct {
		Titulo string `json:"titulo"`
	}](t, client, http.MethodPatch, api+"/photos/"+strconv.FormatInt(uploadedPhoto.ID, 10), map[string]any{
		"titulo": "Smoothie Oreo Final",
	}, http.StatusOK)
	if patchedPhoto.Titulo != "Smoothie Oreo Final" {
		t.Fatalf("PATCH foto inesperado: %+v", patchedPhoto)
	}

	photoDiskPath := filepath.Join(srv.ImagesDir(), filepath.Base(uploadedPhoto.ImagenURL))
	if _, err := os.Stat(photoDiskPath); err != nil {
		t.Fatalf("la foto debería existir en disco: %v", err)
	}

	delReq, _ := http.NewRequest(http.MethodDelete, api+"/photos/"+strconv.FormatInt(uploadedPhoto.ID, 10), nil)
	delResp, err := client.Do(delReq)
	if err != nil || delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /photos falló: err=%v status=%v", err, delResp)
	}
	delResp.Body.Close()

	if _, err := os.Stat(photoDiskPath); !os.IsNotExist(err) {
		t.Fatalf("la foto debería haberse eliminado del disco")
	}
}

func TestExecutionStockDeductionWithSubRecipes(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	srv, err := localapp.Start(ctx, localapp.Options{
		DataDir:               tmpDir,
		Addr:                  "127.0.0.1:0",
		ReleaseMode:           true,
		DisableTrendsAutoSync: true,
	})
	if err != nil {
		t.Fatalf("Start falló: %v", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			t.Errorf("Shutdown falló: %v", err)
		}
	}()

	client := &http.Client{Timeout: 5 * time.Second}
	api := srv.BaseURL() + "/api/v1"

	// 1. Crear ingredientes
	createIng := func(nombre, unidad string) int64 {
		res := doJSON[struct {
			ID int64 `json:"id"`
		}](t, client, http.MethodPost, api+"/ingredients", map[string]any{
			"nombre":      nombre,
			"unidad_base": unidad,
		}, http.StatusCreated)
		return res.ID
	}

	harinaID := createIng("Harina", "g")
	azucarID := createIng("Azúcar", "g")
	lecheID := createIng("Leche", "ml")
	vainillaID := createIng("Vainilla", "ml")

	// 2. Crear jerarquía de 3 niveles: Torta Completa -> Crema Pastelera -> Almíbar
	almibar := doJSON[struct {
		ID int64 `json:"id"`
	}](t, client, http.MethodPost, api+"/recipes", map[string]any{
		"nombre":             "Almíbar",
		"clasificacion":      "rellenos",
		"rendimiento_base":   100,
		"unidad_rendimiento": "g",
		"ingredientes": []map[string]any{
			{"ingrediente_id": azucarID, "cantidad": 50, "unidad": "g"},
		},
	}, http.StatusCreated)

	crema := doJSON[struct {
		ID int64 `json:"id"`
	}](t, client, http.MethodPost, api+"/recipes", map[string]any{
		"nombre":             "Crema Pastelera",
		"clasificacion":      "rellenos",
		"rendimiento_base":   500,
		"unidad_rendimiento": "g",
		"ingredientes": []map[string]any{
			{"ingrediente_id": lecheID, "cantidad": 250, "unidad": "ml"},
			{"ingrediente_id": azucarID, "cantidad": 100, "unidad": "g"},
			{"ingrediente_id": vainillaID, "cantidad": 10, "unidad": "ml"},
		},
		"sub_recetas": []map[string]any{
			{"sub_receta_id": almibar.ID, "cantidad": 100},
		},
	}, http.StatusCreated)

	torta := doJSON[struct {
		ID int64 `json:"id"`
	}](t, client, http.MethodPost, api+"/recipes", map[string]any{
		"nombre":             "Torta Completa",
		"clasificacion":      "pasteleria",
		"rendimiento_base":   1000,
		"unidad_rendimiento": "g",
		"ingredientes": []map[string]any{
			{"ingrediente_id": harinaID, "cantidad": 300, "unidad": "g"},
			{"ingrediente_id": azucarID, "cantidad": 100, "unidad": "g"},
		},
		"sub_recetas": []map[string]any{
			{"sub_receta_id": crema.ID, "cantidad": 500},
		},
	}, http.StatusCreated)

	// 3. Crear stock en despensa
	pantryAzucar := doJSON[struct {
		ID int64 `json:"id"`
	}](t, client, http.MethodPost, api+"/pantry", map[string]any{
		"ingrediente_id": azucarID,
		"nombre":         "Azúcar",
		"categoria":      "reposteria",
		"cantidad":       600,
		"unidad":         "g",
	}, http.StatusCreated)

	pantryLeche := doJSON[struct {
		ID int64 `json:"id"`
	}](t, client, http.MethodPost, api+"/pantry", map[string]any{
		"ingrediente_id": lecheID,
		"nombre":         "Leche",
		"categoria":      "lacteos",
		"cantidad":       1,
		"unidad":         "l",
	}, http.StatusCreated)

	// Harina sin ingrediente_id (prueba fallback por nombre + descuento parcial)
	pantryHarina := doJSON[struct {
		ID int64 `json:"id"`
	}](t, client, http.MethodPost, api+"/pantry", map[string]any{
		"nombre":    "harina",
		"categoria": "reposteria",
		"cantidad":  200,
		"unidad":    "g",
	}, http.StatusCreated)

	// 4. Verificar escalado x2 incluye los 3 niveles
	scaled := doJSON[struct {
		IngredientesConsolidados []struct {
			IngredienteID int64   `json:"ingrediente_id"`
			CantidadTotal float64 `json:"cantidad_total"`
			Unidad        string  `json:"unidad"`
		} `json:"ingredientes_consolidados"`
	}](t, client, http.MethodPost, api+"/recipes/"+strconv.FormatInt(torta.ID, 10)+"/scale", map[string]any{
		"factor": 2,
	}, http.StatusOK)

	gotScaled := make(map[int64]float64)
	for _, c := range scaled.IngredientesConsolidados {
		gotScaled[c.IngredienteID] = c.CantidadTotal
	}
	if gotScaled[harinaID] != 600 || gotScaled[azucarID] != 500 || gotScaled[lecheID] != 500 || gotScaled[vainillaID] != 20 {
		t.Fatalf("consolidado x2 inesperado (esperaba harina=600, azucar=500, leche=500, vainilla=20): %+v", gotScaled)
	}

	// 5. Cancelar ejecución NO debe descontar stock
	exCancel := doJSON[struct {
		ID int64 `json:"id"`
	}](t, client, http.MethodPost, api+"/recipes/"+strconv.FormatInt(torta.ID, 10)+"/executions", map[string]any{
		"factor": 1,
	}, http.StatusCreated)

	doJSON[map[string]any](t, client, http.MethodPatch, api+"/executions/"+strconv.FormatInt(exCancel.ID, 10), map[string]any{
		"estado": "cancelled",
	}, http.StatusOK)

	getPantryQty := func(id int64) float64 {
		res := doJSON[struct {
			Cantidad float64 `json:"cantidad"`
		}](t, client, http.MethodGet, api+"/pantry/"+strconv.FormatInt(id, 10), nil, http.StatusOK)
		return res.Cantidad
	}

	if getPantryQty(pantryAzucar.ID) != 600 || getPantryQty(pantryLeche.ID) != 1 || getPantryQty(pantryHarina.ID) != 200 {
		t.Fatalf("una ejecución cancelada no debería modificar el stock")
	}

	// 6. Completar ejecución x2 debe descontar directos + sub-recetas
	exRun := doJSON[struct {
		ID int64 `json:"id"`
	}](t, client, http.MethodPost, api+"/recipes/"+strconv.FormatInt(torta.ID, 10)+"/executions", map[string]any{
		"factor": 2,
	}, http.StatusCreated)

	finished := doJSON[struct {
		Estado          string `json:"estado"`
		StockDeductions []struct {
			IngredienteID int64   `json:"ingrediente_id"`
			Descontado    float64 `json:"descontado"`
			Faltante      float64 `json:"faltante"`
			Estado        string  `json:"estado"`
		} `json:"stock_deductions"`
	}](t, client, http.MethodPatch, api+"/executions/"+strconv.FormatInt(exRun.ID, 10), map[string]any{
		"estado":           "completed",
		"rendimiento_real": 1950,
	}, http.StatusOK)

	if finished.Estado != "completed" {
		t.Fatalf("esperaba estado completed, obtuve %s", finished.Estado)
	}

	dedByIng := make(map[int64]string)
	for _, d := range finished.StockDeductions {
		dedByIng[d.IngredienteID] = d.Estado
	}
	if dedByIng[azucarID] != "deducted" || dedByIng[lecheID] != "deducted" || dedByIng[harinaID] != "partial" || dedByIng[vainillaID] != "not_found" {
		t.Fatalf("estados de descuento inesperados: %+v (%+v)", dedByIng, finished.StockDeductions)
	}

	if got := getPantryQty(pantryAzucar.ID); got != 100 {
		t.Fatalf("esperaba azúcar=100 g tras descontar 500 g, obtuve %v", got)
	}
	if got := getPantryQty(pantryLeche.ID); got != 0.5 {
		t.Fatalf("esperaba leche=0.5 l tras descontar 500 ml, obtuve %v", got)
	}
	if got := getPantryQty(pantryHarina.ID); got != 0 {
		t.Fatalf("esperaba harina=0 g (clamp), obtuve %v", got)
	}

	// 7. Re-completar la misma ejecución debe fallar con 409 y no descontar de nuevo
	doJSON[map[string]any](t, client, http.MethodPatch, api+"/executions/"+strconv.FormatInt(exRun.ID, 10), map[string]any{
		"estado":           "completed",
		"rendimiento_real": 1950,
	}, http.StatusConflict)

	if got := getPantryQty(pantryAzucar.ID); got != 100 {
		t.Fatalf("un reintento de cierre no debe descontar nuevamente, azúcar=%v", got)
	}
}
