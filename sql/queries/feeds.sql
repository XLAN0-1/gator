-- name: CreateFeed :one
INSERT INTO feeds(created_at, updated_at, name, url, user_id)
VALUES($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetFeedsSummary :many
SELECT 

f.name as feedName, 
f.url,
u.name as userName

FROM feeds f 
INNER JOIN users u on f.user_id = u.id;

-- name: GetFeedByUrl :one
SELECT 

*

FROM feeds WHERE url = $1;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET last_fetched_at = NOW(),
updated_at = NOW()

WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT 

*

FROM feeds 
ORDER BY last_fetched_at NULLS FIRST 
LIMIT 1;