package handler

import (
	"tasktodo-backend/internal/middleware"
	"tasktodo-backend/internal/service"

	"github.com/gofiber/fiber/v2"
)

type PositionHandler struct {
	positionService *service.PositionService
}

func NewPositionHandler(positionService *service.PositionService) *PositionHandler {
	return &PositionHandler{positionService: positionService}
}

type positionRequest struct {
	Name string `json:"name"`
}

func (h *PositionHandler) List(c *fiber.Ctx) error {
	positions, err := h.positionService.List(c.UserContext(), c.Query("search"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"data": positions})
}

func (h *PositionHandler) GetByID(c *fiber.Ctx) error {
	pos, err := h.positionService.GetByID(c.UserContext(), c.Params("uuid"))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"data": pos})
}

func (h *PositionHandler) Create(c *fiber.Ctx) error {
	var req positionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	pos, err := h.positionService.Create(c.UserContext(), req.Name, middleware.ExtractActorMeta(c))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": pos})
}

func (h *PositionHandler) Update(c *fiber.Ctx) error {
	var req positionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	pos, err := h.positionService.Update(c.UserContext(), c.Params("uuid"), req.Name, middleware.ExtractActorMeta(c))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"data": pos})
}

func (h *PositionHandler) Delete(c *fiber.Ctx) error {
	if err := h.positionService.Delete(c.UserContext(), c.Params("uuid"), middleware.ExtractActorMeta(c)); err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"message": "position deleted"})
}
