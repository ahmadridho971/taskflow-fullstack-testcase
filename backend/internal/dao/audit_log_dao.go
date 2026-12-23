package dao

import (
	"context"
	"time"

	"tasktodo-backend/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// AuditLogDAO defines data access operations for Audit Logs stored in MongoDB.
type AuditLogDAO interface {
	Insert(ctx context.Context, log *model.AuditLog) error
	FindAll(ctx context.Context, filter model.AuditFilter) ([]model.AuditLog, int64, error)
}

type mongoAuditLogDAO struct {
	collection *mongo.Collection
}

// NewMongoAuditLogDAO creates a MongoDB-backed AuditLogDAO.
func NewMongoAuditLogDAO(db *mongo.Database) AuditLogDAO {
	col := db.Collection("audit_logs")
	// Create index on created_at descending for fast log queries
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = col.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "created_at", Value: -1}},
	})
	return &mongoAuditLogDAO{collection: col}
}

func (d *mongoAuditLogDAO) Insert(ctx context.Context, log *model.AuditLog) error {
	_, err := d.collection.InsertOne(ctx, log)
	return err
}

func (d *mongoAuditLogDAO) FindAll(ctx context.Context, filter model.AuditFilter) ([]model.AuditLog, int64, error) {
	query := bson.M{}
	if filter.Entity != "" {
		query["entity"] = filter.Entity
	}
	if filter.Action != "" {
		query["action"] = filter.Action
	}
	if filter.ActorID != "" {
		query["actor_id"] = filter.ActorID
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	skip := (page - 1) * limit

	total, err := d.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetSkip(skip).
		SetLimit(limit)

	cursor, err := d.collection.Find(ctx, query, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	logs := make([]model.AuditLog, 0)
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}
