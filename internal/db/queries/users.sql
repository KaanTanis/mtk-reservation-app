-- name: CreateUser :one
INSERT INTO users (name, email, password_hash, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = ?;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = ?;

-- name: ListUsers :many
SELECT * FROM users ORDER BY id;

-- name: UpdateUserPassword :execrows
UPDATE users SET password_hash = ?, updated_at = ? WHERE email = ?;

-- name: SetUserActive :execrows
UPDATE users SET is_active = ?, updated_at = ? WHERE email = ?;

-- name: UpdateUserPasswordByID :execrows
UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?;

-- name: SetUserActiveByID :execrows
UPDATE users SET is_active = ?, updated_at = ? WHERE id = ?;

-- name: CountActiveUsers :one
SELECT COUNT(*) FROM users WHERE is_active = 1;
