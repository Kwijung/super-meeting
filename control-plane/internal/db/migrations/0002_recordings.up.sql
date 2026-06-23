CREATE TABLE recordings (
    id               uuid PRIMARY KEY,
    room_name        text NOT NULL,
    egress_id        text NOT NULL UNIQUE,
    status           text NOT NULL DEFAULT 'active',
    storage_key      text,
    started_by       text NOT NULL,
    started_at       timestamptz NOT NULL DEFAULT now(),
    ended_at         timestamptz,
    duration_seconds integer,
    size_bytes       bigint
);
CREATE INDEX idx_recordings_room_started ON recordings (room_name, started_at);
