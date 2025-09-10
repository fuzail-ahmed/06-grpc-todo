-- name: CreateTask :one
INSERT INTO tasks (title, description, done)
VALUES ($1, $2, $3)
RETURNING id, title, description, done, created_at, updated_at;

-- name: GetTaskByID :one
SELECT id, title, description, done, created_at, updated_at
FROM tasks
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListTasks :many
SELECT id, title, description, done, created_at, updated_at
FROM tasks
WHERE (done = false OR $1 = FALSE)  -- $1: only_pending false => return all
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateTask :one
UPDATE tasks
SET title = COALESCE($2, title),
    description = COALESCE($3, description),
    done = COALESCE($4, done),
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, title, description, done, created_at, updated_at;

-- name: DeleteTask :exec
UPDATE tasks SET deleted_at = now() WHERE id = $1;
