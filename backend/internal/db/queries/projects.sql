-- Each query needs a "name: FunctionName :kind" comment.
--   :many = returns a list,  :one = returns one row,  :exec = returns nothing

-- name: ListProjects :many
SELECT * FROM projects
ORDER BY created_at DESC;

-- name: GetProject :one
SELECT * FROM projects
WHERE id = $1;

-- name: CreateProject :one
INSERT INTO projects (title, description, status)
VALUES ($1, $2, $3)
RETURNING *;


