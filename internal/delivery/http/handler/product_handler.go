package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/newapp/backend/internal/usecase"
	"github.com/newapp/backend/pkg/response"
	"github.com/newapp/backend/pkg/validator"
)

type ProductHandler struct {
	productUsecase *usecase.ProductUsecase
}

func NewProductHandler(productUsecase *usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{productUsecase: productUsecase}
}

type productRequest struct {
	Name  string `json:"name" validate:"required"`
	Price int64  `json:"price" validate:"min=0"`
	Stock int    `json:"stock" validate:"min=0"`
}

func (h *ProductHandler) Create(c *fiber.Ctx) error {
	var req productRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "payload tidak valid", err)
	}
	if err := validator.Validate(req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "validasi gagal", err)
	}

	ownerID := c.Locals("user_id").(string)
	p, err := h.productUsecase.Create(c.Context(), usecase.CreateProductInput{
		OwnerID: ownerID,
		Name:    req.Name,
		Price:   req.Price,
		Stock:   req.Stock,
	})
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "gagal membuat product", err)
	}
	return response.Success(c, fiber.StatusCreated, "product berhasil dibuat", p)
}

func (h *ProductHandler) List(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	products, total, err := h.productUsecase.List(c.Context(), limit, offset)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "gagal ambil daftar product", err)
	}
	return response.Paginated(c, fiber.StatusOK, "berhasil ambil daftar product", products, response.Meta{
		Limit:  limit,
		Offset: offset,
		Count:  len(products),
		Total:  total,
	})
}

func (h *ProductHandler) GetByID(c *fiber.Ctx) error {
	p, err := h.productUsecase.GetByID(c.Context(), c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "product tidak ditemukan", err)
	}
	return response.Success(c, fiber.StatusOK, "berhasil ambil product", p)
}

func (h *ProductHandler) Update(c *fiber.Ctx) error {
	var req productRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "payload tidak valid", err)
	}
	if err := validator.Validate(req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "validasi gagal", err)
	}

	ownerID := c.Locals("user_id").(string)
	updated, err := h.productUsecase.Update(c.Context(), c.Params("id"), ownerID, usecase.UpdateProductInput{
		Name:  req.Name,
		Price: req.Price,
		Stock: req.Stock,
	})
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "gagal mengubah product", err)
	}
	return response.Success(c, fiber.StatusOK, "product berhasil diperbarui", updated)
}

func (h *ProductHandler) Delete(c *fiber.Ctx) error {
	ownerID := c.Locals("user_id").(string)
	if err := h.productUsecase.Delete(c.Context(), c.Params("id"), ownerID); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "gagal menghapus product", err)
	}
	return response.Success(c, fiber.StatusOK, "product berhasil dihapus", nil)
}
