-- name: MaxTableSortOrder :one
SELECT CAST(COALESCE(MAX(sort_order), 0) AS INTEGER) AS max_sort_order
FROM restaurant_tables;

-- name: SetTableCodeTemp :exec
UPDATE restaurant_tables
SET code = '~tmp~' || id
WHERE id = ?;

-- name: UpdateTable :exec
UPDATE restaurant_tables
SET code = ?, capacity = ?, shape = ?, cx = ?, cy = ?, width = ?, height = ?,
    rotation = ?, group_name = ?, note = ?, is_active = ?, is_reservable = ?,
    updated_at = ?
WHERE id = ?;

-- name: InsertTable :one
INSERT INTO restaurant_tables (
    code, capacity, shape, cx, cy, width, height, rotation,
    group_name, note, is_active, is_reservable, sort_order, created_at, updated_at
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?, ?, ?
)
RETURNING id;
