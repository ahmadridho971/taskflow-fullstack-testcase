package handler

import (
	"strconv"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"

	"github.com/gofiber/fiber/v2"
)

type AuditHandler struct {
	auditDAO dao.AuditLogDAO
}

func NewAuditHandler(auditDAO dao.AuditLogDAO) *AuditHandler {
	return &AuditHandler{auditDAO: auditDAO}
}

func (h *AuditHandler) List(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "20"), 10, 64)

	filter := model.AuditFilter{
		Entity:  c.Query("entity"),
		Action:  c.Query("action"),
		ActorID: c.Query("actor_id"),
		Page:    page,
		Limit:   limit,
	}

	logs, total, err := h.auditDAO.FindAll(c.UserContext(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data": logs,
		"meta": fiber.Map{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}
