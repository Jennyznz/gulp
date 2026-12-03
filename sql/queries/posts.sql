-- name: CreatePost :one
INSERT INTO posts (id, created_at, updated_at, title, url, description, published_at, feed_id) 
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6, 
    $7,
    $8
) RETURNING *;

-- name: GetPostsForUser :many
WITH user_feed_follows AS (
    SELECT * FROM feed_follows
    WHERE feed_follows.user_id = $1
)
SELECT posts.*
FROM user_feed_follows
INNER JOIN posts ON user_feed_follows.feed_id = posts.feed_id
INNER JOIN feeds ON feeds.id = posts.feed_id
ORDER BY
    CASE WHEN @sort::text = 'published' THEN posts.published_at  END DESC NULLS LAST,
    CASE WHEN @sort::text = 'title' THEN lower(posts.title) END ASC,
    CASE WHEN @sort::text = 'feed' THEN lower(feeds.name) END ASC,
    posts.published_at DESC NULLS LAST,
    posts.id DESC
LIMIT @result_limit;