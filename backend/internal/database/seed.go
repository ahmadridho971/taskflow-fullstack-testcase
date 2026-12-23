package database

import (
	"context"
	"log"
	"time"

	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// EnsureSchema runs idempotent DDL statements so the schema exists on startup.
func EnsureSchema(ctx context.Context, pool *pgxpool.Pool) error {
	ddl := `
	CREATE EXTENSION IF NOT EXISTS "pgcrypto";
	CREATE TABLE IF NOT EXISTS users (
		uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		username VARCHAR(100) NOT NULL UNIQUE,
		password TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS positions (
		uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL UNIQUE
	);
	CREATE TABLE IF NOT EXISTS user_positions (
		uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL REFERENCES users(uuid) ON DELETE CASCADE,
		position_id UUID NOT NULL REFERENCES positions(uuid) ON DELETE CASCADE,
		UNIQUE (user_id, position_id)
	);
	CREATE TABLE IF NOT EXISTS tasks (
		uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL REFERENCES users(uuid) ON DELETE CASCADE,
		todo TEXT NOT NULL,
		start_date DATE NOT NULL,
		end_date DATE NOT NULL,
		CONSTRAINT chk_task_dates CHECK (end_date >= start_date)
	);
	`
	_, err := pool.Exec(ctx, ddl)
	return err
}

// SeedInitialData populates demo records if the users table is empty.
func SeedInitialData(ctx context.Context, userDAO dao.UserDAO, posDAO dao.PositionDAO, upDAO dao.UserPositionDAO, taskDAO dao.TaskDAO) {
	count, err := userDAO.Count(ctx)
	if err != nil || count > 0 {
		return
	}

	adminPass, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	budiPass, _ := bcrypt.GenerateFromPassword([]byte("budi123"), bcrypt.DefaultCost)

	admin := &model.User{
		UUID:     uuid.NewString(),
		Name:     "Administrator",
		Username: "admin",
		Password: string(adminPass),
	}
	budi := &model.User{
		UUID:     uuid.NewString(),
		Name:     "Budi Santoso",
		Username: "budi",
		Password: string(budiPass),
	}
	_ = userDAO.Create(ctx, admin)
	_ = userDAO.Create(ctx, budi)

	pos1 := &model.Position{UUID: uuid.NewString(), Name: "Fullstack Developer"}
	pos2 := &model.Position{UUID: uuid.NewString(), Name: "Backend Engineer"}
	pos3 := &model.Position{UUID: uuid.NewString(), Name: "UI/UX Designer"}
	_ = posDAO.Create(ctx, pos1)
	_ = posDAO.Create(ctx, pos2)
	_ = posDAO.Create(ctx, pos3)

	_ = upDAO.Create(ctx, &model.UserPosition{UUID: uuid.NewString(), UserID: admin.UUID, PositionID: pos1.UUID})
	_ = upDAO.Create(ctx, &model.UserPosition{UUID: uuid.NewString(), UserID: budi.UUID, PositionID: pos2.UUID})

	today := time.Now().Format("2006-01-02")
	nextWeek := time.Now().AddDate(0, 0, 7).Format("2006-01-02")

	_ = taskDAO.Create(ctx, &model.Task{
		UUID:      uuid.NewString(),
		UserID:    admin.UUID,
		Todo:      "Setup GoFiber REST API & MongoDB Audit Log",
		StartDate: today,
		EndDate:   nextWeek,
	})
	_ = taskDAO.Create(ctx, &model.Task{
		UUID:      uuid.NewString(),
		UserID:    budi.UUID,
		Todo:      "Review PostgreSQL ERD & UserPositions CRUD",
		StartDate: today,
		EndDate:   nextWeek,
	})

	log.Println("Seeded initial demo data (admin / admin123)")
}
