package service

import (
	"context"
	"errors"
	"strings"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"

	"github.com/google/uuid"
)

// PositionService handles Position CRUD and audit logging.
type PositionService struct {
	positionDAO dao.PositionDAO
	audit       *AuditRecorder
}

// NewPositionService creates a new PositionService.
func NewPositionService(positionDAO dao.PositionDAO, audit *AuditRecorder) *PositionService {
	return &PositionService{positionDAO: positionDAO, audit: audit}
}

func (s *PositionService) List(ctx context.Context, search string) ([]model.Position, error) {
	return s.positionDAO.FindAll(ctx, search)
}

func (s *PositionService) GetByID(ctx context.Context, id string) (*model.Position, error) {
	return s.positionDAO.FindByID(ctx, id)
}

func (s *PositionService) Create(ctx context.Context, name string, meta ActorMeta) (*model.Position, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("position name is required")
	}

	pos := &model.Position{
		UUID: uuid.NewString(),
		Name: name,
	}

	if err := s.positionDAO.Create(ctx, pos); err != nil {
		return nil, err
	}

	s.audit.Record(ctx, meta, "CREATE", "positions", pos.UUID, nil, pos, "SUCCESS")
	return pos, nil
}

func (s *PositionService) Update(ctx context.Context, id, name string, meta ActorMeta) (*model.Position, error) {
	existing, err := s.positionDAO.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("position name is required")
	}

	updated := &model.Position{
		UUID: existing.UUID,
		Name: name,
	}

	if err := s.positionDAO.Update(ctx, updated); err != nil {
		return nil, err
	}

	s.audit.Record(ctx, meta, "UPDATE", "positions", updated.UUID, existing, updated, "SUCCESS")
	return updated, nil
}

func (s *PositionService) Delete(ctx context.Context, id string, meta ActorMeta) error {
	existing, err := s.positionDAO.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.positionDAO.Delete(ctx, id); err != nil {
		return err
	}

	s.audit.Record(ctx, meta, "DELETE", "positions", id, existing, nil, "SUCCESS")
	return nil
}
