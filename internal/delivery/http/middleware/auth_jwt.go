package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/newapp/backend/pkg/jwt"
	"github.com/newapp/backend/pkg/response"
)

// JWTProtected memvalidasi header Authorization: Bearer <token> (harus access
// token) dan menyimpan claims ke fiber.Ctx untuk handler berikutnya.
func JWTProtected(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return response.Error(c, fiber.StatusUnauthorized, "token tidak ditemukan", nil)
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")

		claims, err := jwt.ParseToken(secret, tokenStr)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "token tidak valid", err)
		}
		if claims.Type != jwt.TypeAccess {
			return response.Error(c, fiber.StatusUnauthorized, "gunakan access token untuk mengakses API", nil)
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("role", claims.Role)
		return c.Next()
	}
}

// RequireRole membatasi endpoint hanya untuk role tertentu (misal "admin").
func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, _ := c.Locals("role").(string)
		for _, r := range roles {
			if r == role {
				return c.Next()
			}
		}
		return response.Error(c, fiber.StatusForbidden, "akses ditolak untuk role ini", nil)
	}
}
