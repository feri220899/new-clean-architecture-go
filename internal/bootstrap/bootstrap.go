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

	"github.com/newapp/backend/internal/config"
	httpDelivery "github.com/newapp/backend/internal/delivery/http"
	"github.com/newapp/backend/internal/delivery/http/handler"
	"github.com/newapp/backend/internal/delivery/http/middleware"
	"github.com/newapp/backend/internal/domain/product"
	"github.com/newapp/backend/internal/infrastructure/cache"
	chConn "github.com/newapp/backend/internal/infrastructure/clickhouse"
	"github.com/newapp/backend/internal/infrastructure/database"
	chRepo "github.com/newapp/backend/internal/repository/clickhouse"
	fallbackRepo "github.com/newapp/backend/internal/repository/fallback"
	"github.com/newapp/backend/internal/repository/postgres"
	redisRepo "github.com/newapp/backend/internal/repository/redis"
	"github.com/newapp/backend/internal/usecase"
)

type App struct {
	Cfg     *config.Config
	Fiber   *fiber.App
	closers []func()
}

func New() (*App, error) {
	cfg := config.Load()
	setupLogger(cfg)

	app := &App{Cfg: cfg}

	// --- Infrastructure ---
	db, err := database.New(cfg)
	if err != nil {
		return nil, err
	}
	app.addCloser(func() { _ = db.Close() })

	var kvCache usecase.Cache
	redisClient, err := cache.NewRedisClient(cfg)
	if err != nil {
		slog.Warn("redis tidak tersedia — cache dimatikan", "error", err)
	} else {
		app.addCloser(func() { _ = redisClient.Close() })
		kvCache = redisRepo.NewCacheRepository(redisClient)
	}

	userRepo := postgres.NewUserRepository(db)
	productRepo := postgres.NewProductRepository(db)

	var productReader product.Reader = productRepo
	if cfg.ClickHouse.Enabled() {
		chConn, err := chConn.New(cfg)
		if err != nil {
			slog.Warn("clickhouse tidak tersedia saat startup — baca product pakai SQL", "error", err)
		} else {
			app.addCloser(func() { _ = chConn.Close() })
			productReader = fallbackRepo.NewProductReader(chRepo.NewProductReader(chConn), productRepo)
		}
	}

	userUsecase := usecase.NewUserUsecase(userRepo, usecase.UserUsecaseConfig{
		JWTSecret: cfg.JWT.Secret,
		AccessTTL: time.Duration(cfg.JWT.AccessMinutes) * time.Minute,
	})
	productUsecase := usecase.NewProductUsecase(productReader, productRepo, kvCache)

	handlers := &httpDelivery.Handlers{
		User:    handler.NewUserHandler(userUsecase),
		Product: handler.NewProductHandler(productUsecase),
	}

	app.Fiber = buildFiber(cfg, handlers)
	return app, nil
}

func setupLogger(cfg *config.Config) {
	var logHandler slog.Handler = slog.NewTextHandler(os.Stdout, nil)
	if cfg.App.Env == "production" {
		logHandler = slog.NewJSONHandler(os.Stdout, nil)
	}
	slog.SetDefault(slog.New(logHandler))
}

func buildFiber(cfg *config.Config, handlers *httpDelivery.Handlers) *fiber.App {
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

func (a *App) Close() {
	for i := len(a.closers) - 1; i >= 0; i-- {
		a.closers[i]()
	}
}
