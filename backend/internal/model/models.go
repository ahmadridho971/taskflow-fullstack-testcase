package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents the users table in PostgreSQL.
type User struct {
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Password string `json:"-"`
}

// Position represents the positions table in PostgreSQL.
type Position struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// UserPosition represents the user_positions junction table in PostgreSQL.
type UserPosition struct {
	UUID         string `json:"uuid"`
	UserID       string `json:"user_id"`
	PositionID   string `json:"position_id"`
	UserName     string `json:"user_name,omitempty"`
	Username     string `json:"username,omitempty"`
	PositionName string `json:"position_name,omitempty"`
}

// Task represents the tasks table in PostgreSQL.
type Task struct {
	UUID      string `json:"uuid"`
	UserID    string `json:"user_id"`
	UserName  string `json:"user_name,omitempty"`
	Todo      string `json:"todo"`
	StartDate string `json:"start_date"` // YYYY-MM-DD
	EndDate   string `json:"end_date"`   // YYYY-MM-DD
}

// AuditLog represents an event document stored in MongoDB.
type AuditLog struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	EventID       string             `bson:"event_id" json:"event_id"`
	ActorID       string             `bson:"actor_id" json:"actor_id"`
	ActorUsername string             `bson:"actor_username" json:"actor_username"`
	Action        string             `bson:"action" json:"action"`
	Entity        string             `bson:"entity" json:"entity"`
	EntityID      string             `bson:"entity_id" json:"entity_id"`
	BeforeData    any                `bson:"before_data,omitempty" json:"before_data,omitempty"`
	AfterData     any                `bson:"after_data,omitempty" json:"after_data,omitempty"`
	IPAddress     string             `bson:"ip_address" json:"ip_address"`
	UserAgent     string             `bson:"user_agent" json:"user_agent"`
	Status        string             `bson:"status" json:"status"`
	CreatedAt     time.Time          `bson:"created_at" json:"created_at"`
}

// AuditFilter defines query parameters for listing audit logs.
type AuditFilter struct {
	Entity  string
	Action  string
	ActorID string
	Page    int64
	Limit   int64
}

// TaskFilter defines query parameters for listing tasks.
type TaskFilter struct {
	UserID    string
	Search    string
	StartDate string
	EndDate   string
}
