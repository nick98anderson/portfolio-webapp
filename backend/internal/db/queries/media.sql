-- Each query needs a "name: FunctionName :kind" comment.
--   :many = returns a list,  :one = returns one row,  :exec = returns nothing

-- name: ListMedia :many
SELECT * FROM media
ORDER BY created_at DESC;

-- name: GetMedia :one
SELECT * FROM media
WHERE id = $1;

-- name: CreateMedia :one
INSERT INTO media (title, type, status, rating)
VALUES ($1, $2, $3, $4)
RETURNING *;
