package localapp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"DolceDelizia.RecipeBook/internal/database"
	"DolceDelizia.RecipeBook/internal/execution"
	apphttp "DolceDelizia.RecipeBook/internal/http"
	"DolceDelizia.RecipeBook/internal/ingredient"
	"DolceDelizia.RecipeBook/internal/note"
	"DolceDelizia.RecipeBook/internal/pantry"
	"DolceDelizia.RecipeBook/internal/photo"
	"DolceDelizia.RecipeBook/internal/recipe"
	"DolceDelizia.RecipeBook/internal/trends"
	"DolceDelizia.RecipeBook/internal/upcoming"
	"github.com/gin-gonic/gin"
)

const appDirName = "DolceDelizia"

// DefaultDataDir devuelve la carpeta de datos del usuario según el sistema operativo:
//   - Windows: %AppData%\DolceDelizia
//   - macOS:   ~/Library/Application Support/DolceDelizia
//   - Linux:   ~/.config/DolceDelizia
func DefaultDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("obteniendo carpeta de configuración del usuario: %w", err)
	}
	return filepath.Join(base, appDirName), nil
}

type Options struct {
	DataDir                string
	Addr                   string
	ReleaseMode            bool
	DisableTrendsAutoSync  bool
	AllowPrivateTrendHosts bool
}

type Server struct {
	httpServer *http.Server
	db         *sql.DB
	trendsSvc  *trends.Service
	bgCancel   context.CancelFunc
	baseURL    string
	dataDir    string
	dbPath     string
	imagesDir  string
}

func (s *Server) BaseURL() string   { return s.baseURL }
func (s *Server) DataDir() string   { return s.dataDir }
func (s *Server) DBPath() string    { return s.dbPath }
func (s *Server) ImagesDir() string { return s.imagesDir }

func Start(ctx context.Context, opts Options) (*Server, error) {
	dataDir := opts.DataDir
	if dataDir == "" {
		var err error
		dataDir, err = DefaultDataDir()
		if err != nil {
			return nil, err
		}
	}

	imagesDir := filepath.Join(dataDir, "images")
	if err := os.MkdirAll(imagesDir, 0o755); err != nil {
		return nil, fmt.Errorf("creando carpeta de imágenes: %w", err)
	}

	dbPath := filepath.Join(dataDir, "dolcedelizia.db")
	db, err := database.OpenSQLite(ctx, dbPath)
	if err != nil {
		return nil, err
	}

	if opts.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}

	ingredientRepo := ingredient.NewRepository(db)
	ingredientSvc := ingredient.NewService(ingredientRepo)
	ingredientHandler := ingredient.NewHandler(ingredientSvc)

	recipeRepo := recipe.NewRepository(db)
	recipeSvc := recipe.NewService(recipeRepo, imagesDir)
	recipeHandler := recipe.NewHandler(recipeSvc)

	executionRepo := execution.NewRepository(db)
	executionSvc := execution.NewService(executionRepo, recipeSvc)
	executionHandler := execution.NewHandler(executionSvc)

	pantryRepo := pantry.NewRepository(db)
	pantrySvc := pantry.NewService(pantryRepo)
	pantryHandler := pantry.NewHandler(pantrySvc)

	noteRepo := note.NewRepository(db)
	noteSvc := note.NewService(noteRepo)
	noteHandler := note.NewHandler(noteSvc)

	upcomingRepo := upcoming.NewRepository(db)
	upcomingSvc := upcoming.NewService(upcomingRepo)
	upcomingHandler := upcoming.NewHandler(upcomingSvc)

	photoRepo := photo.NewRepository(db)
	photoSvc := photo.NewService(photoRepo, imagesDir)
	photoHandler := photo.NewHandler(photoSvc)

	trendsCfg := trends.DefaultConfig(imagesDir)
	if opts.DisableTrendsAutoSync {
		trendsCfg.AutoSync = false
	}
	trendsRepo := trends.NewRepository(db)
	trendsFetcher := trends.NewFetcher(opts.AllowPrivateTrendHosts)
	trendsSvc := trends.NewService(trendsRepo, trendsFetcher, upcomingSvc, trendsCfg)
	if err := trendsSvc.EnsureSeeded(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("inicializando fuentes de tendencias: %w", err)
	}
	trendsHandler := trends.NewHandler(trendsSvc)

	router := apphttp.NewRouter(db, imagesDir, apphttp.Handlers{
		Ingredient: ingredientHandler,
		Recipe:     recipeHandler,
		Execution:  executionHandler,
		Pantry:     pantryHandler,
		Note:       noteHandler,
		Upcoming:   upcomingHandler,
		Photo:      photoHandler,
		Trends:     trendsHandler,
	})

	addr := opts.Addr
	if addr == "" {
		addr = "127.0.0.1:0"
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("escuchando en %s: %w", addr, err)
	}

	httpSrv := &http.Server{
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	bgCtx, bgCancel := context.WithCancel(context.Background())
	trendsSvc.Start(bgCtx)

	srv := &Server{
		httpServer: httpSrv,
		db:         db,
		trendsSvc:  trendsSvc,
		bgCancel:   bgCancel,
		baseURL:    "http://" + ln.Addr().String(),
		dataDir:    dataDir,
		dbPath:     dbPath,
		imagesDir:  imagesDir,
	}

	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("error en servidor HTTP local", "error", err)
		}
	}()

	return srv, nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	var firstErr error
	if s.bgCancel != nil {
		s.bgCancel()
	}
	if s.trendsSvc != nil {
		s.trendsSvc.Wait()
	}
	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(ctx); err != nil {
			firstErr = err
		}
	}
	if s.db != nil {
		_, _ = s.db.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE);")
		if err := s.db.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
