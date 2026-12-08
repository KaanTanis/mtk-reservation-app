-- name: RevokeActiveShareTokens :exec
UPDATE share_tokens SET revoked_at = sqlc.arg(revoked_at)
WHERE reservation_id = sqlc.arg(reservation_id) AND revoked_at IS NULL;

-- name: InsertShareToken :exec
INSERT INTO share_tokens (reservation_id, token_hash, created_at) VALUES (?, ?, ?);

-- name: GetActiveShareByReservation :one
SELECT id, created_at, last_accessed_at FROM share_tokens
WHERE reservation_id = ? AND revoked_at IS NULL;

-- name: GetPublicShareByHash :one
-- Active token plus the few columns a guest may see. Expiry (30 days after the
-- event) is checked in Go from event_date.
SELECT st.id AS token_id, st.last_accessed_at,
       r.id AS reservation_id, r.guest_name, r.party_size, r.status, r.public_note,
       e.name AS event_name, e.event_date
FROM share_tokens st
JOIN reservations r ON r.id = st.reservation_id
JOIN events e ON e.id = r.event_id
WHERE st.token_hash = ? AND st.revoked_at IS NULL;

-- name: TouchShareToken :exec
UPDATE share_tokens SET last_accessed_at = sqlc.arg(now)
WHERE id = sqlc.arg(id)
  AND (last_accessed_at IS NULL OR last_accessed_at < sqlc.arg(older_than));

-- name: ListActiveTables :many
SELECT * FROM restaurant_tables WHERE is_active = 1
ORDER BY sort_order, id;
