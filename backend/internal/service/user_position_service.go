package service

import (
	"context"
	"errors"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"

	"github.com/google/uuid"
)

// UserPositionService handles UserPosition CRUD and audit logging.
type UserPositionService struct {
	upDAO dao.UserPositionDAO
	audit *AuditRecorder
}

// NewUserPositionService creates a new UserPositionService.
func NewUserPositionService(upDAO dao.UserPositionDAO, audit *AuditRecorder) *UserPositionService {
	return &UserPositionService{upDAO: upDAO, audit: audit}
}

func (s *UserPositionService) List(ctx context.Context) ([]model.UserPosition, error) {
	return s.upDAO.FindAll(ctx)
}

func (s *UserPositionService) GetByID(ctx context.Context, id string) (*model.UserPosition, error) {
	return s.upDAO.FindByID(ctx, id)
}

func (s *UserPositionService) Create(ctx context.Context, userID, positionID string, meta ActorMeta) (*model.UserPosition, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return nil, errors.New("valid user_id UUID is required")
	}
	if _, err := uuid.Parse(positionID); err != nil {
		return nil, errors.New("valid position_id UUID is required")
	}

	up := &model.UserPosition{
		UUID:       uuid.NewString(),
		UserID:     userID,
		PositionID: positionID,
	}

	if err := s.upDAO.Create(ctx, up); err != nil {
		return nil, err
	}

	created, err := s.upDAO.FindByID(ctx, up.UUID)
	if err != nil {
		created = up
	}

	s.audit.Record(ctx, meta, "CREATE", "user_positions", up.UUID, nil, created, "SUCCESS")
	return created, nil
}

func (s *UserPositionService) Update(ctx context.Context, id, userID, positionID string, meta ActorMeta) (*model.UserPosition, error) {
	existing, err := s.upDAO.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if _, err := uuid.Parse(userID); err != nil {
		return nil, errors.New("valid user_id UUID is required")
	}
	if _, err := uuid.Parse(positionID); err != nil {
		return nil, errors.New("valid position_id UUID is required")
	}

	up := &model.UserPosition{
		UUID:       id,
		UserID:     userID,
		PositionID: positionID,
	}

	if err := s.upDAO.Update(ctx, up); err != nil {
		return nil, err
	}

	updated, err := s.upDAO.FindByID(ctx, id)
	if err != nil {
		updated = up
	}

	s.audit.Record(ctx, meta, "UPDATE", "user_positions", id, existing, updated, "SUCCESS")
	return updated, nil
}

func (s *UserPositionService) Delete(ctx context.Context, id string, meta ActorMeta) error {
	existing, err := s.upDAO.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.upDAO.Delete(ctx, id); err != nil {
		return err
	}

	s.audit.Record(ctx, meta, "DELETE", "user_positions", id, existing, nil, "SUCCESS")
	return nil
}
