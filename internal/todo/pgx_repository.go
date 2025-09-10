package todo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// pgxRepository implements Repository using pgxpool.Pool
type pgxRepository struct {
	pool *pgxpool.Pool
}

// NewPGXRepository builds a new repo from a pgx pool
func NewPGXRepository(pool *pgxpool.Pool) Repository {
	return &pgxRepository{pool: pool}
}

// SQL statements (simple and explicit)
const (
	createTaskSQL = `
INSERT INTO tasks (title, description, done)
VALUES ($1, $2, $3)
RETURNING id, title, description, done, created_at, updated_at;
`

	getTaskSQL = `
SELECT id, title, description, done, created_at, updated_at, deleted_at
FROM tasks
WHERE id = $1 AND deleted_at IS NULL;
`

	listTasksSQL = `
SELECT id, title, description, done, created_at, updated_at
FROM tasks
WHERE ($1 = false OR done = false)
AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;
`

	countTasksSQL = `
SELECT COUNT(1) FROM tasks WHERE ($1 = false OR done = false) AND deleted_at IS NULL;
`

	updateTaskSQL = `
UPDATE tasks
SET title = $2,
    description = $3,
    done = $4,
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, title, description, done, created_at, updated_at;
`

	markCompleteSQL = `
UPDATE tasks
SET done = $2, updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, title, description, done, created_at, updated_at;
`

	deleteTaskSQL = `
UPDATE tasks
SET deleted_at = now()
WHERE id = $1;
`
)

// CreateTask inserts a new task and returns it with timestamps/ID populated.
func (r *pgxRepository) CreateTask(ctx context.Context, t *Task) (*Task, error) {
	row := r.pool.QueryRow(ctx, createTaskSQL, t.Title, t.Description, t.Done)
	var res Task
	if err := row.Scan(&res.ID, &res.Title, &res.Description, &res.Done, &res.CreatedAt, &res.UpdatedAt); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return &res, nil
}

// GetTask fetches a task by id. Returns error if not found.
func (r *pgxRepository) GetTask(ctx context.Context, id int64) (*Task, error) {
	row := r.pool.QueryRow(ctx, getTaskSQL, id)
	var res Task
	var deletedAt *time.Time
	if err := row.Scan(&res.ID, &res.Title, &res.Description, &res.Done, &res.CreatedAt, &res.UpdatedAt, &deletedAt); err != nil {
		// pgx returns pgx.ErrNoRows for not found
		if errors.Is(err, context.Canceled) {
			return nil, err
		}
		return nil, fmt.Errorf("get task: %w", err)
	}
	res.DeletedAt = deletedAt
	return &res, nil
}

// ListTasks returns a slice of tasks and total count (for pagination).
func (r *pgxRepository) ListTasks(ctx context.Context, onlyPending bool, limit, offset int) ([]*Task, int, error) {
	rows, err := r.pool.Query(ctx, listTasksSQL, onlyPending, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list tasks query: %w", err)
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, &t)
	}
	if rows.Err() != nil {
		return nil, 0, fmt.Errorf("rows error: %w", rows.Err())
	}

	// get total count for pagination
	var total int
	if err := r.pool.QueryRow(ctx, countTasksSQL, onlyPending).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count tasks: %w", err)
	}

	return tasks, total, nil
}

// UpdateTask fully updates title/description/done. Caller should set fields appropriately.
func (r *pgxRepository) UpdateTask(ctx context.Context, t *Task) (*Task, error) {
	row := r.pool.QueryRow(ctx, updateTaskSQL, t.ID, t.Title, t.Description, t.Done)
	var res Task
	if err := row.Scan(&res.ID, &res.Title, &res.Description, &res.Done, &res.CreatedAt, &res.UpdatedAt); err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}
	return &res, nil
}

// MarkComplete toggles done state and returns updated task
func (r *pgxRepository) MarkComplete(ctx context.Context, id int64, done bool) (*Task, error) {
	row := r.pool.QueryRow(ctx, markCompleteSQL, id, done)
	var res Task
	if err := row.Scan(&res.ID, &res.Title, &res.Description, &res.Done, &res.CreatedAt, &res.UpdatedAt); err != nil {
		return nil, fmt.Errorf("mark complete: %w", err)
	}
	return &res, nil
}

// DeleteTask performs a soft-delete by setting deleted_at.
func (r *pgxRepository) DeleteTask(ctx context.Context, id int64) error {
	cmd, err := r.pool.Exec(ctx, deleteTaskSQL, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("delete task: no rows affected (id=%d)", id)
	}
	return nil
}
