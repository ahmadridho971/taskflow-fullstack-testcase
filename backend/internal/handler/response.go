package handler

import (
	"errors"

	"tasktodo-backend/internal/dao"

	"github.com/gofiber/fiber/v2"
)

func handleServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, dao.ErrNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, dao.ErrConflict):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, dao.ErrInvalidReference):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
}
