package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/newapp/backend/internal/usecase"
	"github.com/newapp/backend/pkg/response"
	"github.com/newapp/backend/pkg/validator"
)

type UserHandler struct {
	userUsecase *usecase.UserUsecase
}

func NewUserHandler(userUsecase *usecase.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: userUsecase}
}

type registerRequest struct {
	FullName string `json:"full_name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// Register membuat akun baru.
func (h *UserHandler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "payload tidak valid", err)
	}
	if err := validator.Validate(req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "validasi gagal", err)
	}

	newUser, err := h.userUsecase.Register(c.Context(), usecase.RegisterInput{
		FullName: req.FullName,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "gagal registrasi", err)
	}
	return response.Success(c, fiber.StatusCreated, "registrasi berhasil", newUser)
}

// Login memverifikasi kredensial dan mengembalikan access token.
func (h *UserHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "payload tidak valid", err)
	}
	if err := validator.Validate(req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "validasi gagal", err)
	}

	token, u, err := h.userUsecase.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "login gagal", err)
	}
	return response.Success(c, fiber.StatusOK, "login berhasil", fiber.Map{
		"access_token": token,
		"user":         u,
	})
}

// Me mengembalikan profil user yang sedang login.
func (h *UserHandler) Me(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	u, err := h.userUsecase.Profile(c.Context(), userID)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "user tidak ditemukan", err)
	}
	return response.Success(c, fiber.StatusOK, "berhasil ambil profil", u)
}
