package dao

import (
	"context"
	"errors"
	"strings"

	"tasktodo-backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserDAO defines data access operations for Users.
type UserDAO interface {
	Create(ctx context.Context, user *model.User) error
	FindAll(ctx context.Context, search string) ([]model.User, error)
	FindByID(ctx context.Context, id string) (*model.User, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id string) error
	Count(ctx context.Context) (int64, error)
}

type postgresUserDAO struct {
	db *pgxpool.Pool
}

// NewPostgresUserDAO creates a PostgreSQL-backed UserDAO.
func NewPostgresUserDAO(db *pgxpool.Pool) UserDAO {
	return &postgresUserDAO{db: db}
}

func (d *postgresUserDAO) Create(ctx context.Context, user *model.User) error {
	query := `INSERT INTO users (uuid, name, username, password) VALUES ($1, $2, $3, $4)`
	_, err := d.db.Exec(ctx, query, user.UUID, user.Name, user.Username, user.Password)
	return mapPgError(err)
}

func (d *postgresUserDAO) FindAll(ctx context.Context, search string) ([]model.User, error) {
	query := `SELECT uuid::text, name, username FROM users`
	var args []any
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		query += ` WHERE name ILIKE $1 OR username ILIKE $1`
		args = append(args, "%"+trimmed+"%")
	}
	query += ` ORDER BY name ASC`

	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.UUID, &u.Name, &u.Username); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (d *postgresUserDAO) FindByID(ctx context.Context, id string) (*model.User, error) {
	query := `SELECT uuid::text, name, username, password FROM users WHERE uuid = $1`
	var u model.User
	err := d.db.QueryRow(ctx, query, id).Scan(&u.UUID, &u.Name, &u.Username, &u.Password)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (d *postgresUserDAO) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `SELECT uuid::text, name, username, password FROM users WHERE username = $1`
	var u model.User
	err := d.db.QueryRow(ctx, query, username).Scan(&u.UUID, &u.Name, &u.Username, &u.Password)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (d *postgresUserDAO) Update(ctx context.Context, user *model.User) error {
	query := `UPDATE users SET name = $1, username = $2, password = $3 WHERE uuid = $4`
	tag, err := d.db.Exec(ctx, query, user.Name, user.Username, user.Password, user.UUID)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (d *postgresUserDAO) Delete(ctx context.Context, id string) error {
	tag, err := d.db.Exec(ctx, `DELETE FROM users WHERE uuid = $1`, id)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (d *postgresUserDAO) Count(ctx context.Context) (int64, error) {
	var total int64
	err := d.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&total)
	return total, err
}

func mapPgError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			return ErrConflict
		case "23503": // foreign_key_violation
			return ErrInvalidReference
		}
	}
	return err
}
