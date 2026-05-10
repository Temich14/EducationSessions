-- name: InsertSession :one
INSERT INTO sessions (
    id,
    request_id,
    user_id,
    course_id,
    resource_id,
    launch_type,
    status,
    started_at,
    ended_at,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING *;

-- name: GetSessionByID :one
SELECT * FROM sessions
WHERE id = $1 LIMIT 1;

-- name: GetSessionByRequestID :one
SELECT * FROM sessions
WHERE request_id = $1 LIMIT 1;

-- name: TouchSessionHeartbeat :one
UPDATE sessions
SET updated_at = $2
WHERE id = $1 AND status = 'ACTIVE'
RETURNING *;

-- name: EndSession :one
UPDATE sessions
SET status = $2,
    ended_at = $3,
    updated_at = $4
WHERE id = $1 AND status = 'ACTIVE'
RETURNING *;

-- name: ExpireSession :one
UPDATE sessions
SET status = $2,
    ended_at = $3,
    updated_at = $4
WHERE id = $1 AND status = 'ACTIVE'
RETURNING *;

-- name: ListStaleActiveSessions :many
SELECT * FROM sessions
WHERE status = 'ACTIVE'
  AND updated_at < $1
ORDER BY updated_at ASC
LIMIT $2;

-- name: InsertOutbox :one
INSERT INTO outbox (aggregate_id, event_type, payload, created_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListPendingOutbox :many
SELECT * FROM outbox
WHERE published_at IS NULL
ORDER BY id ASC
LIMIT $1;

-- name: MarkOutboxPublished :exec
UPDATE outbox
SET published_at = $2
WHERE id = $1 AND published_at IS NULL;
