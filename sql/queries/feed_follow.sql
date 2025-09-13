-- name: CreateFeedFollow :one
WITH inserted_feed as (
    INSERT INTO feed_follows(created_at, updated_at, user_id, feed_id)
    VALUES($1, $2, $3, $4)
    RETURNING *
)

SELECT 

inserted_feed.*,
feeds.name as feedName,
users.name as userName

FROM inserted_feed
INNER JOIN users on inserted_feed.user_id = users.id 
INNER  JOIN feeds on inserted_feed.feed_id = feeds.id;

-- name: GetFeedFollowsForUser :many
SELECT 

feed_follows.id, 
feeds.name as feedName,
users.name as userName

FROM feed_follows
INNER JOIN feeds on feed_follows.feed_id = feeds.id
INNER JOIN users on feed_follows.user_id = users.id

WHERE users.id = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;