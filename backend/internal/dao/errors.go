package dao

import "errors"

var (
	// ErrNotFound is returned when a requested record does not exist.
	ErrNotFound = errors.New("record not found")
	// ErrConflict is returned when a unique constraint is violated.
	ErrConflict = errors.New("record already exists")
	// ErrInvalidReference is returned when a foreign key reference does not exist.
	ErrInvalidReference = errors.New("referenced record does not exist")
)
