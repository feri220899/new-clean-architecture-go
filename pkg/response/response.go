package response

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

// Envelope adalah format response API yang konsisten di seluruh endpoint.
type Envelope struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Meta menyertakan info pagination pada endpoint list.
type Meta struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Count  int `json:"count"`
	Total  int `json:"total,omitempty"`
}

func Paginated(c *fiber.Ctx, statusCode int, message string, data interface{}, meta Meta) error {
	return c.Status(statusCode).JSON(Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    &meta,
	})
}

func Success(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
	return c.Status(statusCode).JSON(Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error mengirim response gagal. Untuk 5xx, detail error dicatat ke log
// (bukan dikirim ke client, agar informasi internal tidak bocor); untuk 4xx,
// detail dianggap aman ditampilkan karena berasal dari kesalahan input user.
func Error(c *fiber.Ctx, statusCode int, message string, err error) error {
	resp := Envelope{
		Success: false,
		Message: message,
	}

	if statusCode >= 500 {
		requestID, _ := c.Locals("requestid").(string)
		slog.Error("request gagal",
			"status", statusCode,
			"message", message,
			"error", err,
			"method", c.Method(),
			"path", c.Path(),
			"request_id", requestID,
		)
	} else if err != nil {
		resp.Error = err.Error()
	}

	return c.Status(statusCode).JSON(resp)
}
