-- name: CreateMessage :one
INSERT INTO messages (coach_id, client_id, sender, message)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListMessagesBetweenCoachAndClient :many
SELECT *
FROM messages
WHERE coach_id = $1 AND client_id = $2
ORDER BY created_at ASC;

-- name: ListMessagesForCoach :many
SELECT *
FROM messages
WHERE coach_id = $1
ORDER BY created_at DESC;

-- name: ListMessagesForClient :many
SELECT *
FROM messages
WHERE client_id = $1
ORDER BY created_at DESC;

-- name: DeleteMessage :exec
DELETE FROM messages WHERE id = $1;
