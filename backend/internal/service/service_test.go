package service

import (
	"context"
	"testing"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"

	"github.com/google/uuid"
)

type mockUserDAO struct {
	users map[string]model.User
}

func newMockUserDAO() *mockUserDAO {
	return &mockUserDAO{users: make(map[string]model.User)}
}

func (m *mockUserDAO) Create(_ context.Context, u *model.User) error {
	for _, existing := range m.users {
		if existing.Username == u.Username {
			return dao.ErrConflict
		}
	}
	m.users[u.UUID] = *u
	return nil
}

func (m *mockUserDAO) FindAll(_ context.Context, _ string) ([]model.User, error) {
	out := make([]model.User, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, u)
	}
	return out, nil
}

func (m *mockUserDAO) FindByID(_ context.Context, id string) (*model.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, dao.ErrNotFound
	}
	return &u, nil
}

func (m *mockUserDAO) FindByUsername(_ context.Context, username string) (*model.User, error) {
	for _, u := range m.users {
		if u.Username == username {
			copyU := u
			return &copyU, nil
		}
	}
	return nil, dao.ErrNotFound
}

func (m *mockUserDAO) Update(_ context.Context, u *model.User) error {
	if _, ok := m.users[u.UUID]; !ok {
		return dao.ErrNotFound
	}
	m.users[u.UUID] = *u
	return nil
}

func (m *mockUserDAO) Delete(_ context.Context, id string) error {
	if _, ok := m.users[id]; !ok {
		return dao.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

func (m *mockUserDAO) Count(_ context.Context) (int64, error) {
	return int64(len(m.users)), nil
}

type mockAuditDAO struct {
	logs []model.AuditLog
}

func (m *mockAuditDAO) Insert(_ context.Context, log *model.AuditLog) error {
	m.logs = append(m.logs, *log)
	return nil
}

func (m *mockAuditDAO) FindAll(_ context.Context, _ model.AuditFilter) ([]model.AuditLog, int64, error) {
	return m.logs, int64(len(m.logs)), nil
}

type mockTaskDAO struct {
	tasks map[string]model.Task
}

func newMockTaskDAO() *mockTaskDAO {
	return &mockTaskDAO{tasks: make(map[string]model.Task)}
}

func (m *mockTaskDAO) Create(_ context.Context, t *model.Task) error {
	m.tasks[t.UUID] = *t
	return nil
}
func (m *mockTaskDAO) FindAll(_ context.Context, _ model.TaskFilter) ([]model.Task, error) {
	out := make([]model.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		out = append(out, t)
	}
	return out, nil
}
func (m *mockTaskDAO) FindByID(_ context.Context, id string) (*model.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, dao.ErrNotFound
	}
	return &t, nil
}
func (m *mockTaskDAO) Update(_ context.Context, t *model.Task) error {
	if _, ok := m.tasks[t.UUID]; !ok {
		return dao.ErrNotFound
	}
	m.tasks[t.UUID] = *t
	return nil
}
func (m *mockTaskDAO) Delete(_ context.Context, id string) error {
	if _, ok := m.tasks[id]; !ok {
		return dao.ErrNotFound
	}
	delete(m.tasks, id)
	return nil
}
func (m *mockTaskDAO) Count(_ context.Context) (int64, error) {
	return int64(len(m.tasks)), nil
}

func TestUserAndAuthAuditFlow(t *testing.T) {
	ctx := context.Background()
	userDAO := newMockUserDAO()
	auditDAO := &mockAuditDAO{}
	recorder := NewAuditRecorder(auditDAO)

	userSvc := NewUserService(userDAO, recorder)
	authSvc := NewAuthService(userDAO, recorder, "test-secret", 1)

	meta := ActorMeta{ActorID: "system", ActorUsername: "system", IPAddress: "127.0.0.1"}
	created, err := userSvc.Create(ctx, "Ridho", "ridho", "secret123", meta)
	if err != nil {
		t.Fatalf("expected user creation to succeed, got %v", err)
	}

	// Password should be redacted in audit log
	if len(auditDAO.logs) != 1 || auditDAO.logs[0].Action != "CREATE" {
		t.Fatalf("expected 1 CREATE audit log, got %+v", auditDAO.logs)
	}
	afterMap, ok := auditDAO.logs[0].AfterData.(map[string]any)
	if !ok || afterMap["password"] != "[REDACTED]" {
		t.Fatalf("expected password to be redacted in audit log, got %+v", auditDAO.logs[0].AfterData)
	}

	// Login success
	res, err := authSvc.Login(ctx, "ridho", "secret123", meta)
	if err != nil || res.Token == "" {
		t.Fatalf("expected login success with token, got err=%v", err)
	}
	if res.User.UUID != created.UUID {
		t.Fatalf("expected user UUID %s, got %s", created.UUID, res.User.UUID)
	}

	// Login failure
	_, err = authSvc.Login(ctx, "ridho", "wrongpass", meta)
	if err == nil {
		t.Fatal("expected login failure on wrong password")
	}
	if len(auditDAO.logs) != 3 || auditDAO.logs[2].Action != "LOGIN_FAILED" {
		t.Fatalf("expected LOGIN_FAILED audit log, got %+v", auditDAO.logs)
	}
}

func TestTaskValidation(t *testing.T) {
	ctx := context.Background()
	taskDAO := newMockTaskDAO()
	auditDAO := &mockAuditDAO{}
	taskSvc := NewTaskService(taskDAO, NewAuditRecorder(auditDAO))
	meta := ActorMeta{ActorID: "u1", ActorUsername: "ridho"}

	validUID := uuid.NewString()
	_, err := taskSvc.Create(ctx, validUID, "Test todo", "2026-12-25", "2026-12-20", meta)
	if err == nil {
		t.Fatal("expected error when end_date is earlier than start_date")
	}

	task, err := taskSvc.Create(ctx, validUID, "Build GoFiber API", "2026-12-20", "2026-12-25", meta)
	if err != nil {
		t.Fatalf("expected valid task creation to succeed, got %v", err)
	}
	if len(auditDAO.logs) != 1 || auditDAO.logs[0].Entity != "tasks" || auditDAO.logs[0].EntityID != task.UUID {
		t.Fatalf("expected task CREATE audit log, got %+v", auditDAO.logs)
	}
}
