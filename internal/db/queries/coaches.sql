-- name: CreateCoach :one
INSERT INTO coaches (name, email, phone, password_hash)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCoachByID :one
SELECT * FROM coaches WHERE id = $1 LIMIT 1;

-- name: GetCoachByEmail :one
SELECT * FROM coaches WHERE email = $1 LIMIT 1;

-- name: ListCoaches :many
SELECT * FROM coaches ORDER BY created_at DESC;

-- name: UpdateCoach :one
UPDATE coaches
SET name = $2, email = $3, phone = $4
WHERE id = $1
RETURNING *;

-- name: DeleteCoach :exec
DELETE FROM coaches WHERE id = $1;
