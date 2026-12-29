-- name: CreateShorts :one
INSERT INTO shorts (short_name, original_url) VALUES ($1, $2)
RETURNING id, original_url, short_name, short_name as short_url;

-- name: GetShort :one
SELECT id, original_url, short_name, short_name as short_url FROM shorts WHERE id = $1;

-- name: ListShorts :many
SELECT id, original_url, short_name, short_name as short_url 
FROM shorts 
ORDER BY 
    CASE WHEN @sort_by::text = 'id' AND @sort_order::text = 'DESC' THEN id END DESC,
    CASE WHEN @sort_by::text = 'short_name' AND @sort_order::text = 'ASC' THEN short_name END ASC,
    CASE WHEN @sort_by::text = 'short_name' AND @sort_order::text = 'DESC' THEN short_name END DESC,
    CASE WHEN @sort_by::text = 'short_url'  AND @sort_order::text = 'ASC' THEN short_name END ASC,
    CASE WHEN @sort_by::text = 'short_url' AND @sort_order::text = 'DESC' THEN short_name END DESC,
    CASE WHEN @sort_by::text = 'original_url' AND @sort_order::text = 'ASC' THEN original_url END ASC,
    CASE WHEN @sort_by::text = 'original_url' AND @sort_order::text = 'DESC' THEN original_url END DESC,
    id ASC
LIMIT $1 OFFSET $2;

-- name: GetTotalShorts :one
SELECT COUNT(id) AS total FROM shorts;

-- name: UpdateShort :one
UPDATE shorts SET short_name = $2, original_url = $3 
WHERE id = $1 
RETURNING id, original_url, short_name, short_name as short_url;

-- name: DeleteShort :execrows
DELETE FROM shorts WHERE id = $1;

-- name: GetShortByShortName :one
SELECT id, original_url FROM shorts WHERE short_name = $1 LIMIT 1;