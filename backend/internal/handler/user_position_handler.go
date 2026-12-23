package handler

import (
	"tasktodo-backend/internal/middleware"
	"tasktodo-backend/internal/service"

	"github.com/gofiber/fiber/v2"
)

type UserPositionHandler struct {
	upService *service.UserPositionService
}

func NewUserPositionHandler(upService *service.UserPositionService) *UserPositionHandler {
	return &UserPositionHandler{upService: upService}
}

type userPositionRequest struct {
	UserID     string `json:"user_id"`
	PositionID string `json:"position_id"`
}

func (h *UserPositionHandler) List(c *fiber.Ctx) error {
	items, err := h.upService.List(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"data": items})
}

func (h *UserPositionHandler) GetByID(c *fiber.Ctx) error {
	item, err := h.upService.GetByID(c.UserContext(), c.Params("uuid"))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"data": item})
}

func (h *UserPositionHandler) Create(c *fiber.Ctx) error {
	var req userPositionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	item, err := h.upService.Create(c.UserContext(), req.UserID, req.PositionID, middleware.ExtractActorMeta(c))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": item})
}

func (h *UserPositionHandler) Update(c *fiber.Ctx) error {
	var req userPositionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	item, err := h.upService.Update(c.UserContext(), c.Params("uuid"), req.UserID, req.PositionID, middleware.ExtractActorMeta(c))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"data": item})
}

func (h *UserPositionHandler) Delete(c *fiber.Ctx) error {
	if err := h.upService.Delete(c.UserContext(), c.Params("uuid"), middleware.ExtractActorMeta(c)); err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"message": "user position deleted"})
}
