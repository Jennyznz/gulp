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
SELECT posts.*,
    feeds.name AS feed_name,
    COUNT(*) OVER () AS total_count
FROM user_feed_follows
INNER JOIN posts ON user_feed_follows.feed_id = posts.feed_id
INNER JOIN feeds ON feeds.id = posts.feed_id
WHERE 
    (sqlc.narg('since')::timestamp IS NULL OR posts.published_at >= sqlc.narg('since')::timestamp)
    AND 
    (sqlc.narg('until')::timestamp IS NULL OR posts.published_at <= sqlc.narg('until')::timestamp)
    AND
    (sqlc.narg('addedBy')::uuid IS NULL OR feeds.user_id = sqlc.narg('addedBy')::uuid)
ORDER BY
    CASE WHEN @sort::text = 'published' AND @sort_order:: text = 'desc' THEN posts.published_at END DESC,
    CASE WHEN @sort::text = 'published' AND @sort_order:: text = 'asc' THEN posts.published_at END ASC,
    CASE WHEN @sort::text = 'title' AND @sort_order:: text = 'asc' THEN lower(posts.title) END ASC,
    CASE WHEN @sort::text = 'title' AND @sort_order:: text = 'desc' THEN lower(posts.title) END DESC,
    CASE WHEN @sort::text = 'feed' AND @sort_order:: text = 'asc' THEN lower(feeds.name) END ASC,
    CASE WHEN @sort::text = 'feed' AND @sort_order:: text = 'desc' THEN lower(feeds.name) END DESC,
    posts.published_at DESC NULLS LAST,
    posts.id DESC
LIMIT @result_limit
OFFSET @result_offset;