package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/newapp/backend/internal/delivery/http/handler"
	"github.com/newapp/backend/internal/delivery/http/middleware"
)

// Handlers mengumpulkan seluruh handler agar mudah di-inject ke router.
type Handlers struct {
	User    *handler.UserHandler
	Product *handler.ProductHandler
}

// SetupRoutes mendaftarkan seluruh endpoint REST API.
func SetupRoutes(app *fiber.App, h *Handlers, jwtSecret string) {
	api := app.Group("/api/v1")

	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "message": "API is running"})
	})

	authRequired := middleware.JWTProtected(jwtSecret)

	// Auth (publik)
	auth := api.Group("/auth")
	auth.Post("/register", h.User.Register)
	auth.Post("/login", h.User.Login)

	// User (butuh login)
	users := api.Group("/users", authRequired)
	users.Get("/me", h.User.Me)

	// Product — baca publik, tulis butuh login
	products := api.Group("/products")
	products.Get("/", h.Product.List)
	products.Get("/:id", h.Product.GetByID)
	products.Post("/", authRequired, h.Product.Create)
	products.Put("/:id", authRequired, h.Product.Update)
	products.Delete("/:id", authRequired, h.Product.Delete)
}
