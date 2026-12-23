package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

// AuthService handles authentication and session audit events.
type AuthService struct {
	userDAO    dao.UserDAO
	audit      *AuditRecorder
	jwtSecret  []byte
	expiresHrs int
}

// NewAuthService creates a new AuthService.
func NewAuthService(userDAO dao.UserDAO, audit *AuditRecorder, jwtSecret string, expiresHrs int) *AuthService {
	return &AuthService{
		userDAO:    userDAO,
		audit:      audit,
		jwtSecret:  []byte(jwtSecret),
		expiresHrs: expiresHrs,
	}
}

// LoginResult returns the signed JWT and authenticated user info.
type LoginResult struct {
	Token string     `json:"token"`
	User  model.User `json:"user"`
}

// Login validates credentials, generates a JWT, and logs the authentication event.
func (s *AuthService) Login(ctx context.Context, username, password string, meta ActorMeta) (*LoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.userDAO.FindByUsername(ctx, username)
	if err != nil {
		meta.ActorUsername = username
		s.audit.Record(ctx, meta, "LOGIN_FAILED", "auth", "", nil, map[string]any{"username": username, "reason": "user not found"}, "FAILED")
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		meta.ActorID = user.UUID
		meta.ActorUsername = user.Username
		s.audit.Record(ctx, meta, "LOGIN_FAILED", "auth", user.UUID, nil, map[string]any{"username": username, "reason": "wrong password"}, "FAILED")
		return nil, ErrInvalidCredentials
	}

	claims := jwt.MapClaims{
		"sub":      user.UUID,
		"username": user.Username,
		"name":     user.Name,
		"exp":      time.Now().Add(time.Duration(s.expiresHrs) * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	meta.ActorID = user.UUID
	meta.ActorUsername = user.Username
	s.audit.Record(ctx, meta, "LOGIN_SUCCESS", "auth", user.UUID, nil, sanitizeUserForAudit(user), "SUCCESS")

	return &LoginResult{
		Token: signed,
		User: model.User{
			UUID:     user.UUID,
			Name:     user.Name,
			Username: user.Username,
		},
	}, nil
}

// Logout records a logout event in the audit log.
func (s *AuthService) Logout(ctx context.Context, meta ActorMeta) {
	s.audit.Record(ctx, meta, "LOGOUT", "auth", meta.ActorID, nil, nil, "SUCCESS")
}

// GetProfile returns the currently authenticated user's profile.
func (s *AuthService) GetProfile(ctx context.Context, userID string) (*model.User, error) {
	return s.userDAO.FindByID(ctx, userID)
}
