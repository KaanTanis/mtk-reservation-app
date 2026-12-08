-- 0001_init: full MVP schema (docs/PLAN.md §5).
-- All timestamps are INTEGER unix seconds, UTC. Booleans are INTEGER 0/1.
-- Text columns that may be empty are NOT NULL DEFAULT '' to keep the Go side free of NullString.

CREATE TABLE users (
    id            INTEGER PRIMARY KEY,
    name          TEXT    NOT NULL,
    email         TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    password_hash TEXT    NOT NULL,
    is_active     INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at    INTEGER NOT NULL,
    updated_at    INTEGER NOT NULL
) STRICT;

-- token_hash = hex(sha256(cookie token)); the plain token never touches the DB.
CREATE TABLE sessions (
    token_hash TEXT    PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL,
    created_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;

CREATE INDEX idx_sessions_user ON sessions (user_id);
CREATE INDEX idx_sessions_expires ON sessions (expires_at);

-- Geometry is in floor-plan SVG units (viewBox 0 0 857 542, same as the reference sketch).
-- (cx, cy) is the table centre; rotation is degrees around the centre.
CREATE TABLE restaurant_tables (
    id            INTEGER PRIMARY KEY,
    code          TEXT    NOT NULL UNIQUE,
    capacity      INTEGER NOT NULL CHECK (capacity > 0),
    shape         TEXT    NOT NULL DEFAULT 'rect' CHECK (shape IN ('rect', 'square', 'round')),
    cx            REAL    NOT NULL,
    cy            REAL    NOT NULL,
    width         REAL    NOT NULL CHECK (width > 0),
    height        REAL    NOT NULL CHECK (height > 0),
    rotation      REAL    NOT NULL DEFAULT 0,
    group_name    TEXT    NOT NULL DEFAULT '',
    note          TEXT    NOT NULL DEFAULT '',
    is_active     INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    is_reservable INTEGER NOT NULL DEFAULT 1 CHECK (is_reservable IN (0, 1)),
    sort_order    INTEGER NOT NULL DEFAULT 0,
    created_at    INTEGER NOT NULL,
    updated_at    INTEGER NOT NULL
) STRICT;

-- An organisation (yılbaşı programı, düğün, ...): one evening, every table booked for
-- the whole event. There are no time slots.
CREATE TABLE events (
    id         INTEGER PRIMARY KEY,
    name       TEXT    NOT NULL,
    event_date TEXT    NOT NULL CHECK (event_date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX idx_events_date ON events (event_date);

-- status: 'option' (talep, kapora bekleniyor) and 'confirmed' (kesin) hold their tables;
-- 'cancelled' does not.
CREATE TABLE reservations (
    id                       INTEGER PRIMARY KEY,
    event_id                 INTEGER NOT NULL REFERENCES events (id),
    guest_name               TEXT    NOT NULL,
    guest_phone              TEXT    NOT NULL,
    phone_normalized         TEXT    NOT NULL,
    party_size               INTEGER NOT NULL CHECK (party_size > 0),
    status                   TEXT    NOT NULL CHECK (status IN ('option', 'confirmed', 'cancelled')),
    public_note              TEXT    NOT NULL DEFAULT '',
    internal_note            TEXT    NOT NULL DEFAULT '',
    capacity_override_reason TEXT    NOT NULL DEFAULT '',
    created_by               INTEGER NOT NULL REFERENCES users (id),
    updated_by               INTEGER NOT NULL REFERENCES users (id),
    created_at               INTEGER NOT NULL,
    updated_at               INTEGER NOT NULL
) STRICT;

CREATE INDEX idx_reservations_event ON reservations (event_id, status);

-- Which tables a reservation holds. event_id is copied here so the database itself can
-- guarantee the core rule: within one event a table belongs to at most one active
-- reservation (active = the reservation is not cancelled). Cancelling sets active = 0
-- and keeps the row, so a cancelled booking still shows which tables it had.
CREATE TABLE reservation_tables (
    reservation_id INTEGER NOT NULL REFERENCES reservations (id) ON DELETE CASCADE,
    table_id       INTEGER NOT NULL REFERENCES restaurant_tables (id),
    event_id       INTEGER NOT NULL REFERENCES events (id),
    active         INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    PRIMARY KEY (reservation_id, table_id)
) STRICT, WITHOUT ROWID;

CREATE UNIQUE INDEX idx_one_booking_per_table
    ON reservation_tables (event_id, table_id) WHERE active = 1;

-- token_hash = hex(sha256(url token)). At most one non-revoked token per reservation.
CREATE TABLE share_tokens (
    id               INTEGER PRIMARY KEY,
    reservation_id   INTEGER NOT NULL REFERENCES reservations (id) ON DELETE CASCADE,
    token_hash       TEXT    NOT NULL UNIQUE,
    revoked_at       INTEGER,
    last_accessed_at INTEGER,
    created_at       INTEGER NOT NULL
) STRICT;

CREATE UNIQUE INDEX idx_share_tokens_one_active
    ON share_tokens (reservation_id) WHERE revoked_at IS NULL;
