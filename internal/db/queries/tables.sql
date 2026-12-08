-- name: ListTables :many
SELECT * FROM restaurant_tables
ORDER BY sort_order, id;

-- name: InsertTableIfMissing :execrows
INSERT INTO restaurant_tables (
    code, capacity, shape, cx, cy, width, height, rotation,
    group_name, note, sort_order, created_at, updated_at
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?
)
ON CONFLICT (code) DO NOTHING;

-- name: CountTablesByCapacity :many
SELECT capacity, COUNT(*) AS n
FROM restaurant_tables
WHERE is_active = 1
GROUP BY capacity
ORDER BY capacity;

-- name: GetTablesByIDs :many
SELECT * FROM restaurant_tables WHERE id IN (sqlc.slice('ids'));
