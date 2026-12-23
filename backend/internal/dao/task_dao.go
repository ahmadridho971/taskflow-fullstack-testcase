package dao

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"tasktodo-backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TaskDAO defines data access operations for Tasks.
type TaskDAO interface {
	Create(ctx context.Context, task *model.Task) error
	FindAll(ctx context.Context, filter model.TaskFilter) ([]model.Task, error)
	FindByID(ctx context.Context, id string) (*model.Task, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id string) error
	Count(ctx context.Context) (int64, error)
}

type postgresTaskDAO struct {
	db *pgxpool.Pool
}

// NewPostgresTaskDAO creates a PostgreSQL-backed TaskDAO.
func NewPostgresTaskDAO(db *pgxpool.Pool) TaskDAO {
	return &postgresTaskDAO{db: db}
}

func (d *postgresTaskDAO) Create(ctx context.Context, task *model.Task) error {
	query := `INSERT INTO tasks (uuid, user_id, todo, start_date, end_date) VALUES ($1, $2, $3, $4, $5)`
	_, err := d.db.Exec(ctx, query, task.UUID, task.UserID, task.Todo, task.StartDate, task.EndDate)
	return mapPgError(err)
}

func (d *postgresTaskDAO) FindAll(ctx context.Context, filter model.TaskFilter) ([]model.Task, error) {
	query := `
		SELECT t.uuid::text, t.user_id::text, u.name, t.todo,
		       to_char(t.start_date, 'YYYY-MM-DD'), to_char(t.end_date, 'YYYY-MM-DD')
		FROM tasks t
		JOIN users u ON u.uuid = t.user_id`

	var conditions []string
	var args []any
	argIdx := 1

	if filter.UserID != "" {
		conditions = append(conditions, fmt.Sprintf("t.user_id = $%d", argIdx))
		args = append(args, filter.UserID)
		argIdx++
	}
	if trimmed := strings.TrimSpace(filter.Search); trimmed != "" {
		conditions = append(conditions, fmt.Sprintf("t.todo ILIKE $%d", argIdx))
		args = append(args, "%"+trimmed+"%")
		argIdx++
	}
	if filter.StartDate != "" {
		conditions = append(conditions, fmt.Sprintf("t.start_date >= $%d", argIdx))
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		conditions = append(conditions, fmt.Sprintf("t.end_date <= $%d", argIdx))
		args = append(args, filter.EndDate)
		argIdx++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY t.start_date ASC, t.end_date ASC"

	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]model.Task, 0)
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.UUID, &t.UserID, &t.UserName, &t.Todo, &t.StartDate, &t.EndDate); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (d *postgresTaskDAO) FindByID(ctx context.Context, id string) (*model.Task, error) {
	query := `
		SELECT t.uuid::text, t.user_id::text, u.name, t.todo,
		       to_char(t.start_date, 'YYYY-MM-DD'), to_char(t.end_date, 'YYYY-MM-DD')
		FROM tasks t
		JOIN users u ON u.uuid = t.user_id
		WHERE t.uuid = $1`

	var t model.Task
	err := d.db.QueryRow(ctx, query, id).Scan(&t.UUID, &t.UserID, &t.UserName, &t.Todo, &t.StartDate, &t.EndDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (d *postgresTaskDAO) Update(ctx context.Context, task *model.Task) error {
	query := `UPDATE tasks SET user_id = $1, todo = $2, start_date = $3, end_date = $4 WHERE uuid = $5`
	tag, err := d.db.Exec(ctx, query, task.UserID, task.Todo, task.StartDate, task.EndDate, task.UUID)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (d *postgresTaskDAO) Delete(ctx context.Context, id string) error {
	tag, err := d.db.Exec(ctx, `DELETE FROM tasks WHERE uuid = $1`, id)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (d *postgresTaskDAO) Count(ctx context.Context) (int64, error) {
	var total int64
	err := d.db.QueryRow(ctx, `SELECT COUNT(*) FROM tasks`).Scan(&total)
	return total, err
}
