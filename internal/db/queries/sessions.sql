-- name: CreateSession :one
INSERT INTO sessions (client_id, coach_id, start_time, end_time, status)
VALUES ($1, $2, $3, $4, 'booked')
RETURNING *;

-- name: GetSessionByID :one
SELECT * FROM sessions WHERE id = $1 LIMIT 1;

-- name: ListSessionsForCoach :many
SELECT * FROM sessions
WHERE coach_id = $1
ORDER BY start_time ASC;

-- name: ListSessionsForClient :many
SELECT * FROM sessions
WHERE client_id = $1
ORDER BY start_time ASC;

-- name: UpdateSessionStatus :one
UPDATE sessions
SET status = $2
WHERE id = $1
RETURNING *;

-- name: CancelSession :one
UPDATE sessions
SET status = 'cancelled'
WHERE id = $1
RETURNING *;

-- name: CheckSessionOverlap :many
SELECT *
FROM sessions
WHERE coach_id = $1
  AND status = 'booked'
  AND (
        (start_time < $3 AND end_time > $2) -- overlapping logic
      );
