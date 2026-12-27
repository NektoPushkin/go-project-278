-- name: AddToVisits :exec
INSERT INTO shorts_visits (link_id, ip, user_agent, referer, status) VALUES ($1, $2, $3, $4, $5);

-- name: VisitsList :many
SELECT id, link_id, created_at, ip, user_agent, status FROM shorts_visits
ORDER BY 
    CASE WHEN @sort_by::text = 'id' AND @sort_order::text = 'DESC' THEN id END DESC,
    CASE WHEN @sort_by::text = 'link_id' AND @sort_order::text = 'ASC' THEN link_id END ASC,
    CASE WHEN @sort_by::text = 'link_id' AND @sort_order::text = 'DESC' THEN link_id END DESC,
    CASE WHEN @sort_by::text = 'ip'  AND @sort_order::text = 'ASC' THEN ip END ASC,
    CASE WHEN @sort_by::text = 'ip' AND @sort_order::text = 'DESC' THEN ip END DESC,
    CASE WHEN @sort_by::text = 'status' AND @sort_order::text = 'ASC' THEN status END ASC,
    CASE WHEN @sort_by::text = 'status' AND @sort_order::text = 'DESC' THEN status END DESC,
    CASE WHEN @sort_by::text = 'created_at' AND @sort_order::text = 'ASC' THEN created_at END ASC,
    CASE WHEN @sort_by::text = 'created_at' AND @sort_order::text = 'DESC' THEN created_at END DESC,
    id ASC
LIMIT $1 OFFSET $2;

-- name: GetTotalVisits :one
SELECT COUNT(id) AS total FROM shorts_visits;
