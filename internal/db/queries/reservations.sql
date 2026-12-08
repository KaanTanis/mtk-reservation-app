-- name: InsertReservation :one
INSERT INTO reservations (
    event_id, guest_name, guest_phone, phone_normalized, party_size, status,
    public_note, internal_note, capacity_override_reason,
    created_by, updated_by, created_at, updated_at
) VALUES (
    ?, ?, ?, ?, ?, ?,
    ?, ?, ?,
    ?, ?, ?, ?
)
RETURNING id;

-- name: UpdateReservation :exec
UPDATE reservations SET
    guest_name = ?, guest_phone = ?, phone_normalized = ?, party_size = ?,
    public_note = ?, internal_note = ?, capacity_override_reason = ?,
    updated_by = ?, updated_at = ?
WHERE id = ?;

-- name: SetReservationStatus :exec
UPDATE reservations SET status = ?, updated_by = ?, updated_at = ? WHERE id = ?;

-- name: GetReservation :one
SELECT * FROM reservations WHERE id = ?;

-- name: ListEventReservations :many
SELECT * FROM reservations WHERE event_id = ? ORDER BY created_at, id;

-- name: InsertReservationTable :exec
INSERT INTO reservation_tables (reservation_id, table_id, event_id, active) VALUES (?, ?, ?, ?);

-- name: DeleteReservationTables :exec
DELETE FROM reservation_tables WHERE reservation_id = ?;

-- name: DeactivateReservationTables :exec
UPDATE reservation_tables SET active = 0 WHERE reservation_id = ?;

-- name: ListTablesForReservations :many
SELECT rt.reservation_id, t.id, t.code, t.capacity
FROM reservation_tables rt
JOIN restaurant_tables t ON t.id = rt.table_id
WHERE rt.reservation_id IN (sqlc.slice('reservation_ids'))
ORDER BY rt.reservation_id, t.sort_order, t.id;

-- name: EventOccupancy :many
-- Every table held by an active reservation of the event.
SELECT rt.table_id, rt.reservation_id
FROM reservation_tables rt
WHERE rt.event_id = ? AND rt.active = 1;

-- name: TakenTables :many
-- Which of the given tables another active reservation of the event already holds.
-- (The unique index enforces this anyway; this query turns it into a friendly error.)
SELECT rt.table_id
FROM reservation_tables rt
WHERE rt.event_id = sqlc.arg(event_id)
  AND rt.active = 1
  AND rt.reservation_id != sqlc.arg(exclude_id)
  AND rt.table_id IN (sqlc.slice('table_ids'));
