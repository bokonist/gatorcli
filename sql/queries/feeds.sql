-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
    VALUES ($1, $2, $3, $4, $5, $6)
RETURNING
    *;

-- name: GetFeeds :many
SELECT
    feeds.name AS feed_name,
    feeds.url AS feed_url,
    users.name AS user_name
FROM
    feeds
    LEFT JOIN users ON feeds.user_id = users.id;

-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
        VALUES ($1, $2, $3, $4, $5)
    RETURNING
        *)
    SELECT
        feeds.name AS feed_name,
        users.name AS user_name,
        inserted_feed_follow.*
    FROM
        inserted_feed_follow
            INNER JOIN feeds ON feeds.id = inserted_feed_follow.feed_id
            INNER JOIN users ON users.id = inserted_feed_follow.user_id;

-- name: GetFeedId :one
SELECT
    *
FROM
    feeds
WHERE
    url = $1;

-- name: GetFeedFollowsForUser :many
SELECT
    feeds.name AS feed_name,
    users.name AS user_name,
    ff.*
FROM
    feed_follows ff
    INNER JOIN feeds ON ff.feed_id = feeds.id
    INNER JOIN users ON ff.user_id = users.id
WHERE
    ff.user_id = $1;

-- name: UnfollowFeed :one
DELETE FROM feed_follows ff
WHERE ff.user_id = $1
    AND ff.feed_id = $2
RETURNING
    *;

-- name: MarkFeedFetched :exec
UPDATE
    feeds
SET
    last_fetched_at = $2,
    updated_at = $3
WHERE
    feeds.id = $1;

-- name: GetNextFeedToFetch :one
SELECT
    *
FROM
    feeds
ORDER BY
    last_fetched_at nulls FIRST
LIMIT 1;

