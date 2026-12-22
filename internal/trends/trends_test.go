package trends

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/upcoming"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		text    string
		wantCat string
	}{
		{"Cheesecake de frutos rojos sin horno", "cheesecakes"},
		{"Receta de galletas con chispas de chocolate para Navidad", "galletas"},
		{"Brownies saludables de avena y cacao", "brownies"},
		{"Tiramisú clásico italiano", "postres-frios"},
		{"Smoothie de fresa y vainilla", "bebidas"},
		{"Trufas de chocolate oscuro", "chocolate"},
		{"Postre sorpresa misterioso", "otros"},
	}

	for _, tc := range cases {
		cat, _ := Classify(tc.text)
		if cat != tc.wantCat {
			t.Errorf("Classify(%q) = %q, want %q", tc.text, cat, tc.wantCat)
		}
	}
}

func TestParseFeedRSSAndAtom(t *testing.T) {
	rss := `<?xml version="1.0" encoding="UTF-8"?>
	<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/">
		<channel>
			<title>Blog Dulce</title>
			<item>
				<title>Cupcakes de Vainilla</title>
				<link>https://example.com/cupcakes</link>
				<description><![CDATA[<p>Esponjosos y suaves</p>]]></description>
				<pubDate>Mon, 21 Dec 2026 10:00:00 +0000</pubDate>
				<media:thumbnail url="https://example.com/cupcake.jpg"/>
			</item>
		</channel>
	</rss>`

	title, entries, err := ParseFeed([]byte(rss))
	if err != nil {
		t.Fatalf("ParseFeed RSS falló: %v", err)
	}
	if title != "Blog Dulce" || len(entries) != 1 || entries[0].Title != "Cupcakes de Vainilla" || entries[0].ImageURL != "https://example.com/cupcake.jpg" {
		t.Fatalf("RSS inesperado: title=%q entries=%+v", title, entries)
	}

	atom := `<?xml version="1.0" encoding="UTF-8"?>
	<feed xmlns="http://www.w3.org/2005/Atom" xmlns:yt="http://www.youtube.com/xml/schemas/2015" xmlns:media="http://search.yahoo.com/mrss/">
		<title>Canal Repostería</title>
		<entry>
			<yt:videoId>abc123XYZ</yt:videoId>
			<title>Cómo hacer Tarta de Limón</title>
			<link rel="alternate" href="https://www.youtube.com/watch?v=abc123XYZ"/>
			<author><name>Chef Dulce</name></author>
			<published>2026-12-20T15:00:00+00:00</published>
			<media:group>
				<media:thumbnail url="https://i.ytimg.com/vi/abc123XYZ/hqdefault.jpg"/>
				<media:description>Paso a paso fácil</media:description>
			</media:group>
		</entry>
	</feed>`

	atitle, aentries, err := ParseFeed([]byte(atom))
	if err != nil {
		t.Fatalf("ParseFeed Atom falló: %v", err)
	}
	if atitle != "Canal Repostería" || len(aentries) != 1 || aentries[0].VideoID != "abc123XYZ" {
		t.Fatalf("Atom inesperado: title=%q entries=%+v", atitle, aentries)
	}
}

func TestSyncEndToEndAndToUpcoming(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	mediaDir := filepath.Join(tmpDir, "images")
	db, err := database.OpenSQLite(ctx, filepath.Join(tmpDir, "test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite falló: %v", err)
	}
	defer db.Close()

	// Imagen PNG de prueba
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(0, 0, color.RGBA{R: 150, G: 100, B: 220, A: 255})
	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, img)

	var srvURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/reposteria/postres.rss":
			w.Header().Set("Content-Type", "application/rss+xml")
			fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
			<rss version="2.0"><channel><title>Tablero Postres</title>
				<item>
					<title>Cheesecake de Fresa</title>
					<link>%s/pin/123456/</link>
					<description><![CDATA[<a href="%s/pin/123456/"><img src="%s/img/cake.png"/></a> Cremoso y fresco]]></description>
					<pubDate>Mon, 21 Dec 2026 09:00:00 +0000</pubDate>
				</item>
			</channel></rss>`, srvURL, srvURL, srvURL)
		case "/img/cake.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBuf.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	srvURL = ts.URL

	repo := NewRepository(db)
	upRepo := upcoming.NewRepository(db)
	upSvc := upcoming.NewService(upRepo)
	cfg := DefaultConfig(mediaDir)
	cfg.AutoSync = false

	svc := NewService(repo, NewFetcher(true), upSvc, cfg)

	src, err := svc.CreateSource(ctx, CreateSourceInput{
		Nombre: "Tablero Prueba",
		Tipo:   SourcePinterest,
		URL:    srvURL + "/reposteria/postres/",
		Idioma: "es",
	})
	if err != nil {
		t.Fatalf("CreateSource falló: %v", err)
	}

	res, err := svc.Sync(ctx, "manual", src.ID)
	if err != nil {
		t.Fatalf("Sync falló: %v", err)
	}
	if res.Nuevos != 1 || res.ImagenesGuardadas != 1 || res.FuentesConError != 0 {
		t.Fatalf("resultado de sync inesperado: %+v", res)
	}

	items, _, err := svc.ListItems(ctx, ListParams{Categoria: "cheesecakes", Limit: 10})
	if err != nil || len(items) != 1 {
		t.Fatalf("ListItems falló: len=%d err=%v", len(items), err)
	}
	it := items[0]
	if it.TipoContenido != "pin" || !it.ImagenLocal {
		t.Fatalf("item de Pinterest inesperado: %+v", it)
	}
	if _, err := os.Stat(filepath.Join(mediaDir, it.ImagenPath)); err != nil {
		t.Fatalf("la imagen local debería existir en disco: %v", err)
	}

	// Re-sincronizar no duplica
	res2, err := svc.Sync(ctx, "manual", src.ID)
	if err != nil || res2.Nuevos != 0 {
		t.Fatalf("esperaba 0 nuevos en re-sync, obtuve %+v err=%v", res2, err)
	}

	// Guardar en Próximas Creaciones
	created, err := svc.ToUpcoming(ctx, it.ID)
	if err != nil || created.Titulo != "Cheesecake de Fresa" {
		t.Fatalf("ToUpcoming falló: %+v err=%v", created, err)
	}

	// Verificar isDue con intervalo de 24h
	if err := repo.SetKV(ctx, kvLastSync, time.Now().UTC().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	if svc.isDue(ctx) {
		t.Fatalf("isDue debería ser false justo después de sincronizar")
	}
	if err := repo.SetKV(ctx, kvLastSync, time.Now().UTC().Add(-25*time.Hour).Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	if !svc.isDue(ctx) {
		t.Fatalf("isDue debería ser true tras 25h")
	}
}
