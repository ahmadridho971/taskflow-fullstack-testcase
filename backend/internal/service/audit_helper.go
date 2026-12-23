package service

import (
	"context"
	"time"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"

	"github.com/google/uuid"
)

// ActorMeta carries request actor and client metadata for audit logging.
type ActorMeta struct {
	ActorID       string
	ActorUsername string
	IPAddress     string
	UserAgent     string
}

// AuditRecorder centralizes writing structured audit events to MongoDB.
type AuditRecorder struct {
	dao dao.AuditLogDAO
}

// NewAuditRecorder creates an AuditRecorder backed by AuditLogDAO.
func NewAuditRecorder(auditDAO dao.AuditLogDAO) *AuditRecorder {
	return &AuditRecorder{dao: auditDAO}
}

// Record writes an audit log entry. Errors are non-fatal to primary business operations.
func (r *AuditRecorder) Record(ctx context.Context, meta ActorMeta, action, entity, entityID string, beforeData, afterData any, status string) {
	if r == nil || r.dao == nil {
		return
	}
	entry := &model.AuditLog{
		EventID:       uuid.NewString(),
		ActorID:       meta.ActorID,
		ActorUsername: meta.ActorUsername,
		Action:        action,
		Entity:        entity,
		EntityID:      entityID,
		BeforeData:    beforeData,
		AfterData:     afterData,
		IPAddress:     meta.IPAddress,
		UserAgent:     meta.UserAgent,
		Status:        status,
		CreatedAt:     time.Now().UTC(),
	}
	_ = r.dao.Insert(ctx, entry)
}

func sanitizeUserForAudit(u *model.User) map[string]any {
	if u == nil {
		return nil
	}
	return map[string]any{
		"uuid":     u.UUID,
		"name":     u.Name,
		"username": u.Username,
		"password": "[REDACTED]",
	}
}
