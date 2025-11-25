-- name: CreateClient :one
INSERT INTO clients (coach_id, name, email, phone, assessment_notes, sessions_remaining)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetClientByID :one
SELECT * FROM clients WHERE id = $1 LIMIT 1;

-- name: ListClientsForCoach :many
SELECT * FROM clients
WHERE coach_id = $1
ORDER BY created_at DESC;

-- name: UpdateClient :one
UPDATE clients
SET name = $2,
    email = $3,
    phone = $4,
    assessment_notes = $5,
    sessions_remaining = $6
WHERE id = $1
RETURNING *;

-- name: DeleteClient :exec
DELETE FROM clients WHERE id = $1;

-- name: AdjustClientSessions :one
UPDATE clients
SET sessions_remaining = sessions_remaining + $2
WHERE id = $1
RETURNING *;
