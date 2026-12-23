package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"

	"github.com/google/uuid"
)

// TaskService handles Task CRUD and audit logging.
type TaskService struct {
	taskDAO dao.TaskDAO
	audit   *AuditRecorder
}

// NewTaskService creates a new TaskService.
func NewTaskService(taskDAO dao.TaskDAO, audit *AuditRecorder) *TaskService {
	return &TaskService{taskDAO: taskDAO, audit: audit}
}

func (s *TaskService) List(ctx context.Context, filter model.TaskFilter) ([]model.Task, error) {
	return s.taskDAO.FindAll(ctx, filter)
}

func (s *TaskService) GetByID(ctx context.Context, id string) (*model.Task, error) {
	return s.taskDAO.FindByID(ctx, id)
}

func (s *TaskService) Create(ctx context.Context, userID, todo, startDate, endDate string, meta ActorMeta) (*model.Task, error) {
	if err := validateTaskInput(userID, todo, startDate, endDate); err != nil {
		return nil, err
	}

	task := &model.Task{
		UUID:      uuid.NewString(),
		UserID:    userID,
		Todo:      strings.TrimSpace(todo),
		StartDate: startDate,
		EndDate:   endDate,
	}

	if err := s.taskDAO.Create(ctx, task); err != nil {
		return nil, err
	}

	created, err := s.taskDAO.FindByID(ctx, task.UUID)
	if err != nil {
		created = task
	}

	s.audit.Record(ctx, meta, "CREATE", "tasks", task.UUID, nil, created, "SUCCESS")
	return created, nil
}

func (s *TaskService) Update(ctx context.Context, id, userID, todo, startDate, endDate string, meta ActorMeta) (*model.Task, error) {
	existing, err := s.taskDAO.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := validateTaskInput(userID, todo, startDate, endDate); err != nil {
		return nil, err
	}

	task := &model.Task{
		UUID:      id,
		UserID:    userID,
		Todo:      strings.TrimSpace(todo),
		StartDate: startDate,
		EndDate:   endDate,
	}

	if err := s.taskDAO.Update(ctx, task); err != nil {
		return nil, err
	}

	updated, err := s.taskDAO.FindByID(ctx, id)
	if err != nil {
		updated = task
	}

	s.audit.Record(ctx, meta, "UPDATE", "tasks", id, existing, updated, "SUCCESS")
	return updated, nil
}

func (s *TaskService) Delete(ctx context.Context, id string, meta ActorMeta) error {
	existing, err := s.taskDAO.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.taskDAO.Delete(ctx, id); err != nil {
		return err
	}

	s.audit.Record(ctx, meta, "DELETE", "tasks", id, existing, nil, "SUCCESS")
	return nil
}

func validateTaskInput(userID, todo, startDate, endDate string) error {
	if _, err := uuid.Parse(userID); err != nil {
		return errors.New("valid user_id UUID is required")
	}
	if strings.TrimSpace(todo) == "" {
		return errors.New("todo description is required")
	}
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return errors.New("start_date must be in YYYY-MM-DD format")
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return errors.New("end_date must be in YYYY-MM-DD format")
	}
	if end.Before(start) {
		return errors.New("end_date cannot be earlier than start_date")
	}
	return nil
}
