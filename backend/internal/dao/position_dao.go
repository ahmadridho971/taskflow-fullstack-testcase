package dao

import (
	"context"
	"errors"
	"strings"

	"tasktodo-backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PositionDAO defines data access operations for Positions.
type PositionDAO interface {
	Create(ctx context.Context, position *model.Position) error
	FindAll(ctx context.Context, search string) ([]model.Position, error)
	FindByID(ctx context.Context, id string) (*model.Position, error)
	Update(ctx context.Context, position *model.Position) error
	Delete(ctx context.Context, id string) error
	Count(ctx context.Context) (int64, error)
}

type postgresPositionDAO struct {
	db *pgxpool.Pool
}

// NewPostgresPositionDAO creates a PostgreSQL-backed PositionDAO.
func NewPostgresPositionDAO(db *pgxpool.Pool) PositionDAO {
	return &postgresPositionDAO{db: db}
}

func (d *postgresPositionDAO) Create(ctx context.Context, position *model.Position) error {
	query := `INSERT INTO positions (uuid, name) VALUES ($1, $2)`
	_, err := d.db.Exec(ctx, query, position.UUID, position.Name)
	return mapPgError(err)
}

func (d *postgresPositionDAO) FindAll(ctx context.Context, search string) ([]model.Position, error) {
	query := `SELECT uuid::text, name FROM positions`
	var args []any
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		query += ` WHERE name ILIKE $1`
		args = append(args, "%"+trimmed+"%")
	}
	query += ` ORDER BY name ASC`

	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	positions := make([]model.Position, 0)
	for rows.Next() {
		var p model.Position
		if err := rows.Scan(&p.UUID, &p.Name); err != nil {
			return nil, err
		}
		positions = append(positions, p)
	}
	return positions, rows.Err()
}

func (d *postgresPositionDAO) FindByID(ctx context.Context, id string) (*model.Position, error) {
	query := `SELECT uuid::text, name FROM positions WHERE uuid = $1`
	var p model.Position
	err := d.db.QueryRow(ctx, query, id).Scan(&p.UUID, &p.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (d *postgresPositionDAO) Update(ctx context.Context, position *model.Position) error {
	query := `UPDATE positions SET name = $1 WHERE uuid = $2`
	tag, err := d.db.Exec(ctx, query, position.Name, position.UUID)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (d *postgresPositionDAO) Delete(ctx context.Context, id string) error {
	tag, err := d.db.Exec(ctx, `DELETE FROM positions WHERE uuid = $1`, id)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (d *postgresPositionDAO) Count(ctx context.Context) (int64, error) {
	var total int64
	err := d.db.QueryRow(ctx, `SELECT COUNT(*) FROM positions`).Scan(&total)
	return total, err
}
