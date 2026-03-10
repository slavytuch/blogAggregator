-- name: CreatePost :one
INSERT INTO posts (id, created_at, updated_at, title, url, description, published_at, feed_id)
VALUES ($1,
        NOW(),
        NOW(),
        $2,
        $3,
        $4, $5, $6) RETURNING *;

-- name: GetPosts :many
SELECT title, posts.url, description, published_at, feed_id
FROM posts
INNER JOIN public.feeds f on f.id = posts.feed_id
INNER JOIN public.users u on u.id = f.user_id
WHERE u.id = $1
ORDER BY posts.published_at DESC
LIMIT $2;
