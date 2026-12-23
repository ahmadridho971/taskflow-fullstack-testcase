package service

import (
	"context"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"
)

// DashboardSummary holds aggregated metrics for the dashboard.
type DashboardSummary struct {
	TotalUsers     int64        `json:"total_users"`
	TotalPositions int64        `json:"total_positions"`
	TotalTasks     int64        `json:"total_tasks"`
	TotalAuditLogs int64        `json:"total_audit_logs"`
	RecentTasks    []model.Task `json:"recent_tasks"`
}

// DashboardService aggregates summary counts across PostgreSQL and MongoDB.
type DashboardService struct {
	userDAO     dao.UserDAO
	positionDAO dao.PositionDAO
	taskDAO     dao.TaskDAO
	auditDAO    dao.AuditLogDAO
}

// NewDashboardService creates a new DashboardService.
func NewDashboardService(userDAO dao.UserDAO, positionDAO dao.PositionDAO, taskDAO dao.TaskDAO, auditDAO dao.AuditLogDAO) *DashboardService {
	return &DashboardService{
		userDAO:     userDAO,
		positionDAO: positionDAO,
		taskDAO:     taskDAO,
		auditDAO:    auditDAO,
	}
}

func (s *DashboardService) GetSummary(ctx context.Context) (*DashboardSummary, error) {
	usersCount, err := s.userDAO.Count(ctx)
	if err != nil {
		return nil, err
	}
	positionsCount, err := s.positionDAO.Count(ctx)
	if err != nil {
		return nil, err
	}
	tasksCount, err := s.taskDAO.Count(ctx)
	if err != nil {
		return nil, err
	}
	_, auditCount, err := s.auditDAO.FindAll(ctx, model.AuditFilter{Page: 1, Limit: 1})
	if err != nil {
		return nil, err
	}
	tasks, err := s.taskDAO.FindAll(ctx, model.TaskFilter{})
	if err != nil {
		return nil, err
	}
	if len(tasks) > 5 {
		tasks = tasks[:5]
	}

	return &DashboardSummary{
		TotalUsers:     usersCount,
		TotalPositions: positionsCount,
		TotalTasks:     tasksCount,
		TotalAuditLogs: auditCount,
		RecentTasks:    tasks,
	}, nil
}
