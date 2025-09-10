package todo

import (
	"context"
	"time"
)

// Domain model (maps to proto Task fields)
type Task struct {
	ID          int64
	Title       string
	Description string
	Done        bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time // nil if not deleted
}

// Repository defines operations needed by service / handlers.
type Repository interface {
	CreateTask(ctx context.Context, t *Task) (*Task, error)
	GetTask(ctx context.Context, id int64) (*Task, error)
	ListTasks(ctx context.Context, onlyPending bool, limit, offset int) ([]*Task, int, error)
	UpdateTask(ctx context.Context, t *Task) (*Task, error)
	MarkComplete(ctx context.Context, id int64, done bool) (*Task, error)
	DeleteTask(ctx context.Context, id int64) error
}
