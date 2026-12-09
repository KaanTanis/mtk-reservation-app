-- name: ListEventsWithStats :many
SELECT e.id, e.name, e.event_date,
       CAST(COUNT(r.id) AS INTEGER) AS bookings,
       CAST(COALESCE(SUM(r.party_size), 0) AS INTEGER) AS guests,
       CAST(COALESCE(SUM(r.status = 'confirmed'), 0) AS INTEGER) AS confirmed,
       CAST((SELECT COUNT(*) FROM reservation_tables rt WHERE rt.event_id = e.id AND rt.active = 1) AS INTEGER) AS tables_taken
FROM events e
LEFT JOIN reservations r ON r.event_id = e.id AND r.status != 'cancelled'
GROUP BY e.id
ORDER BY e.event_date, e.id;

-- name: GetEvent :one
SELECT * FROM events WHERE id = ?;

-- name: InsertEvent :one
INSERT INTO events (name, event_date, public_token, created_at, updated_at) VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateEvent :execrows
UPDATE events SET name = ?, event_date = ?, updated_at = ? WHERE id = ?;

-- name: CountEventReservations :one
SELECT COUNT(*) FROM reservations WHERE event_id = ?;

-- name: DeleteEvent :execrows
DELETE FROM events WHERE id = ?;

-- name: GetEventByPublicToken :one
SELECT * FROM events WHERE public_token = ? AND public_token <> '';
