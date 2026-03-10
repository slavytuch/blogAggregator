-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES ($1,
        NOW(),
        NOW(),
        $2,
        $3,
        $4) RETURNING *;

-- name: GetFeeds :many
SELECT feeds.name as name, feeds.url as url, users.name as username
FROM feeds
         INNER JOIN users ON feeds.user_id = users.id;

-- name: GetFeedByUrl :one
SELECT id, name
FROM feeds
WHERE url = $1;

-- name: CreateFeedFollow :exec
INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
VALUES ($1, NOW(), NOW(), $2, $3);

-- name: GetFeedFollowsForUser :many
SELECT feeds.name as name, feeds.url as url, users.name as username
FROM feed_follows
         INNER JOIN users ON feed_follows.user_id = users.id
         INNER JOIN feeds ON feed_follows.feed_id = feeds.id
WHERE feed_follows.user_id = $1;


-- name: DeleteFeedFollowByUrl :exec
DELETE
FROM feed_follows
WHERE feed_follows.user_id = $1
  AND feed_follows.feed_id = (SELECT id
                              FROM feeds
                              WHERE url = $2);

-- name: MarkFeedFetched :exec
UPDATE feeds
SET updated_at = NOW(), last_fetched_at = NOW()
WHERE feeds.id = $1;

-- name: GetNextFeedToFetch :one
SELECT id, url, name
FROM feeds
ORDER BY last_fetched_at asc NULLS FIRST;