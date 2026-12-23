package service

import (
	"context"
	"errors"
	"strings"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var ErrValidation = errors.New("validation error")

// UserService handles User CRUD and audit logging.
type UserService struct {
	userDAO dao.UserDAO
	audit   *AuditRecorder
}

// NewUserService creates a new UserService.
func NewUserService(userDAO dao.UserDAO, audit *AuditRecorder) *UserService {
	return &UserService{userDAO: userDAO, audit: audit}
}

func (s *UserService) List(ctx context.Context, search string) ([]model.User, error) {
	return s.userDAO.FindAll(ctx, search)
}

func (s *UserService) GetByID(ctx context.Context, id string) (*model.User, error) {
	return s.userDAO.FindByID(ctx, id)
}

func (s *UserService) Create(ctx context.Context, name, username, password string, meta ActorMeta) (*model.User, error) {
	name = strings.TrimSpace(name)
	username = strings.TrimSpace(username)
	if name == "" || username == "" || len(password) < 6 {
		return nil, errors.New("name, username, and password (min 6 chars) are required")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		UUID:     uuid.NewString(),
		Name:     name,
		Username: username,
		Password: string(hashed),
	}

	if err := s.userDAO.Create(ctx, user); err != nil {
		return nil, err
	}

	s.audit.Record(ctx, meta, "CREATE", "users", user.UUID, nil, sanitizeUserForAudit(user), "SUCCESS")
	return user, nil
}

func (s *UserService) Update(ctx context.Context, id, name, username, password string, meta ActorMeta) (*model.User, error) {
	existing, err := s.userDAO.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	name = strings.TrimSpace(name)
	username = strings.TrimSpace(username)
	if name == "" || username == "" {
		return nil, errors.New("name and username are required")
	}

	before := sanitizeUserForAudit(existing)
	hashedPassword := existing.Password
	if password != "" {
		if len(password) < 6 {
			return nil, errors.New("password must be at least 6 characters")
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		hashedPassword = string(hashed)
	}

	updated := &model.User{
		UUID:     existing.UUID,
		Name:     name,
		Username: username,
		Password: hashedPassword,
	}

	if err := s.userDAO.Update(ctx, updated); err != nil {
		return nil, err
	}

	s.audit.Record(ctx, meta, "UPDATE", "users", updated.UUID, before, sanitizeUserForAudit(updated), "SUCCESS")
	return updated, nil
}

func (s *UserService) Delete(ctx context.Context, id string, meta ActorMeta) error {
	existing, err := s.userDAO.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.userDAO.Delete(ctx, id); err != nil {
		return err
	}

	s.audit.Record(ctx, meta, "DELETE", "users", id, sanitizeUserForAudit(existing), nil, "SUCCESS")
	return nil
}
