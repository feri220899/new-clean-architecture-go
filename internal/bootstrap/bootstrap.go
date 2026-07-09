package bootstrap

import (
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/newapp/backend/internal/config"
	httpDelivery "github.com/newapp/backend/internal/delivery/http"
	"github.com/newapp/backend/internal/delivery/http/handler"
	"github.com/newapp/backend/internal/delivery/http/middleware"
	"github.com/newapp/backend/internal/infrastructure/cache"
	"github.com/newapp/backend/internal/infrastructure/database"
	"github.com/newapp/backend/internal/repository/postgres"
	redisRepo "github.com/newapp/backend/internal/repository/redis"
	"github.com/newapp/backend/internal/usecase"
)

// App membungkus seluruh dependency aplikasi yang sudah ter-wiring: konfigurasi,
// connection pool database, dan instance Fiber siap dijalankan. Menyimpannya
// dalam satu struct memudahkan pengujian dan proses shutdown yang rapi.
type App struct {
	Cfg     *config.Config
	Fiber   *fiber.App
	closers []func()
}

// New menyiapkan seluruh layer aplikasi (infrastructure → repository → usecase →
// handler → HTTP) dan mengembalikannya sebagai App yang siap dijalankan.
// Inilah kode yang sebelumnya menumpuk di main(); dipindah ke sini agar main
// tetap tipis dan wiring mudah diuji.
func New() (*App, error) {
	cfg := config.Load()
	setupLogger(cfg)

	app := &App{Cfg: cfg}

	// --- Infrastructure ---
	dbPool, err := database.NewPostgresPool(cfg)
	if err != nil {
		return nil, err
	}
	app.addCloser(dbPool.Close)

	// Redis opsional: tanpa Redis, cache dimatikan (API tetap jalan).
	var kvCache usecase.Cache
	redisClient, err := cache.NewRedisClient(cfg)
	if err != nil {
		slog.Warn("redis tidak tersedia — cache dimatikan", "error", err)
	} else {
		app.addCloser(func() { _ = redisClient.Close() })
		kvCache = redisRepo.NewCacheRepository(redisClient)
	}

	// --- Repository (implementasi konkret dari domain interface) ---
	userRepo := postgres.NewUserRepository(dbPool)
	productRepo := postgres.NewProductRepository(dbPool)

	// --- Usecase (business logic) ---
	userUsecase := usecase.NewUserUsecase(userRepo, usecase.UserUsecaseConfig{
		JWTSecret: cfg.JWT.Secret,
		AccessTTL: time.Duration(cfg.JWT.AccessMinutes) * time.Minute,
	})
	productUsecase := usecase.NewProductUsecase(productRepo, kvCache)

	// --- Handler (HTTP delivery) ---
	handlers := &httpDelivery.Handlers{
		User:    handler.NewUserHandler(userUsecase),
		Product: handler.NewProductHandler(productUsecase),
	}

	// --- Fiber App ---
	app.Fiber = buildFiber(cfg, handlers, dbPool)
	return app, nil
}

func setupLogger(cfg *config.Config) {
	var logHandler slog.Handler = slog.NewTextHandler(os.Stdout, nil)
	if cfg.App.Env == "production" {
		logHandler = slog.NewJSONHandler(os.Stdout, nil)
	}
	slog.SetDefault(slog.New(logHandler))
}

func buildFiber(cfg *config.Config, handlers *httpDelivery.Handlers, _ *pgxpool.Pool) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "New Clean Architecture API",
		BodyLimit:    1 * 1024 * 1024,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORS.Origins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))
	app.Use(limiter.New(limiter.Config{
		Max:        300,
		Expiration: time.Minute,
	}))
	app.Use(middleware.RequestLogger())

	httpDelivery.SetupRoutes(app, handlers, cfg.JWT.Secret)
	return app
}

func (a *App) addCloser(fn func()) {
	a.closers = append(a.closers, fn)
}

// Close melepas seluruh resource (DB pool, Redis, dll) dalam urutan terbalik.
func (a *App) Close() {
	for i := len(a.closers) - 1; i >= 0; i-- {
		a.closers[i]()
	}
}
