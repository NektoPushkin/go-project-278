-- name: CreateShorts :one
INSERT INTO shorts (short_name, original_url) VALUES ($1, $2) ON CONFLICT (short_name) 
DO NOTHING RETURNING id, original_url, short_name, short_name as short_url;

-- name: GetShort :one
SELECT id, original_url, short_name, short_name as short_url FROM shorts WHERE id = $1;

-- name: ListShorts :many
SELECT id, original_url, short_name, short_name as short_url 
FROM shorts 
ORDER BY id ASC
LIMIT $1 OFFSET $2;

-- name: GetTotalShorts :one
SELECT COUNT(id) AS total FROM shorts;

-- name: UpdateShort :one
UPDATE shorts SET short_name = $2, original_url = $3 
WHERE id = $1 
RETURNING id, original_url, short_name, short_name as short_url;

-- name: DeleteShort :exec
DELETE FROM shorts WHERE id = $1;

-- name: GetShortIdByShortName :one
SELECT id FROM shorts WHERE short_name = $1 LIMIT 1;