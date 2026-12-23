package handler

import (
	"errors"

	"tasktodo-backend/internal/middleware"
	"tasktodo-backend/internal/service"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	meta := middleware.ExtractActorMeta(c)
	result, err := h.authService.Login(c.UserContext(), req.Username, req.Password, meta)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "login failed"})
	}

	return c.JSON(fiber.Map{"data": result})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	meta := middleware.ExtractActorMeta(c)
	h.authService.Logout(c.UserContext(), meta)
	return c.JSON(fiber.Map{"message": "logged out successfully"})
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	meta := middleware.ExtractActorMeta(c)
	user, err := h.authService.GetProfile(c.UserContext(), meta.ActorID)
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"data": user})
}
