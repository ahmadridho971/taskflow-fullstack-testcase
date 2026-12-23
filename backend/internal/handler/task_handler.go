package handler

import (
	"tasktodo-backend/internal/middleware"
	"tasktodo-backend/internal/model"
	"tasktodo-backend/internal/service"

	"github.com/gofiber/fiber/v2"
)

type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

type taskRequest struct {
	UserID    string `json:"user_id"`
	Todo      string `json:"todo"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

func (h *TaskHandler) List(c *fiber.Ctx) error {
	filter := model.TaskFilter{
		UserID:    c.Query("user_id"),
		Search:    c.Query("search"),
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
	}
	tasks, err := h.taskService.List(c.UserContext(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"data": tasks})
}

func (h *TaskHandler) GetByID(c *fiber.Ctx) error {
	task, err := h.taskService.GetByID(c.UserContext(), c.Params("uuid"))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"data": task})
}

func (h *TaskHandler) Create(c *fiber.Ctx) error {
	var req taskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	task, err := h.taskService.Create(c.UserContext(), req.UserID, req.Todo, req.StartDate, req.EndDate, middleware.ExtractActorMeta(c))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": task})
}

func (h *TaskHandler) Update(c *fiber.Ctx) error {
	var req taskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	task, err := h.taskService.Update(c.UserContext(), c.Params("uuid"), req.UserID, req.Todo, req.StartDate, req.EndDate, middleware.ExtractActorMeta(c))
	if err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"data": task})
}

func (h *TaskHandler) Delete(c *fiber.Ctx) error {
	if err := h.taskService.Delete(c.UserContext(), c.Params("uuid"), middleware.ExtractActorMeta(c)); err != nil {
		return handleServiceError(c, err)
	}
	return c.JSON(fiber.Map{"message": "task deleted"})
}
