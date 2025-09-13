-- name: CreatePost :one
INSERT INTO posts(created_at, updated_at, title, url, description, published_at, feed_id)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetPostForUser :many
SELECT 

posts.*

FROM posts 
INNER JOIN feed_follows on posts.feed_id = feed_follows.feed_id 
INNER JOIN users on feed_follows.user_id = users.id 

WHERE users.id = $1

ORDER BY posts.published_at DESC NULLS LAST
LIMIT $2;