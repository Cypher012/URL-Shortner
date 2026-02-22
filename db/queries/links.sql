-- name: CreateLink :one
INSERT INTO links (short_code, long_url, expires_at)
VALUES (?, ?, ?)
RETURNING *;

-- name: GetLinkByCode :one
SELECT * FROM links
WHERE short_code = ?
LIMIT 1;

-- name: GetLinkByLongURL :one
SELECT * FROM links
WHERE long_url = ?
LIMIT 1;

-- name: IncrementClickCount :exec
UPDATE links
SET click_count = click_count + 1
WHERE short_code = ?;

-- name: GetLinkStats :one
SELECT short_code, long_url, click_count, expires_at, created_at
FROM links
WHERE short_code = ?;


-- name: UpdateShortCode :exec
UPDATE links
SET short_code = ?
WHERE id = ?;
