package dao

import (
	"context"
	"errors"

	"tasktodo-backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserPositionDAO defines data access operations for UserPositions.
type UserPositionDAO interface {
	Create(ctx context.Context, up *model.UserPosition) error
	FindAll(ctx context.Context) ([]model.UserPosition, error)
	FindByID(ctx context.Context, id string) (*model.UserPosition, error)
	Update(ctx context.Context, up *model.UserPosition) error
	Delete(ctx context.Context, id string) error
}

type postgresUserPositionDAO struct {
	db *pgxpool.Pool
}

// NewPostgresUserPositionDAO creates a PostgreSQL-backed UserPositionDAO.
func NewPostgresUserPositionDAO(db *pgxpool.Pool) UserPositionDAO {
	return &postgresUserPositionDAO{db: db}
}

func (d *postgresUserPositionDAO) Create(ctx context.Context, up *model.UserPosition) error {
	query := `INSERT INTO user_positions (uuid, user_id, position_id) VALUES ($1, $2, $3)`
	_, err := d.db.Exec(ctx, query, up.UUID, up.UserID, up.PositionID)
	return mapPgError(err)
}

func (d *postgresUserPositionDAO) FindAll(ctx context.Context) ([]model.UserPosition, error) {
	query := `
		SELECT up.uuid::text, up.user_id::text, up.position_id::text,
		       u.name, u.username, p.name
		FROM user_positions up
		JOIN users u ON u.uuid = up.user_id
		JOIN positions p ON p.uuid = up.position_id
		ORDER BY u.name ASC, p.name ASC`

	rows, err := d.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.UserPosition, 0)
	for rows.Next() {
		var item model.UserPosition
		if err := rows.Scan(&item.UUID, &item.UserID, &item.PositionID, &item.UserName, &item.Username, &item.PositionName); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (d *postgresUserPositionDAO) FindByID(ctx context.Context, id string) (*model.UserPosition, error) {
	query := `
		SELECT up.uuid::text, up.user_id::text, up.position_id::text,
		       u.name, u.username, p.name
		FROM user_positions up
		JOIN users u ON u.uuid = up.user_id
		JOIN positions p ON p.uuid = up.position_id
		WHERE up.uuid = $1`

	var item model.UserPosition
	err := d.db.QueryRow(ctx, query, id).Scan(
		&item.UUID, &item.UserID, &item.PositionID,
		&item.UserName, &item.Username, &item.PositionName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (d *postgresUserPositionDAO) Update(ctx context.Context, up *model.UserPosition) error {
	query := `UPDATE user_positions SET user_id = $1, position_id = $2 WHERE uuid = $3`
	tag, err := d.db.Exec(ctx, query, up.UserID, up.PositionID, up.UUID)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (d *postgresUserPositionDAO) Delete(ctx context.Context, id string) error {
	tag, err := d.db.Exec(ctx, `DELETE FROM user_positions WHERE uuid = $1`, id)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
