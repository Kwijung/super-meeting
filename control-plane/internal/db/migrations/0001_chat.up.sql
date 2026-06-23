CREATE TABLE messages (
    id              uuid PRIMARY KEY,
    room_name       text NOT NULL,
    sender_identity text NOT NULL,
    body            text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    edited_at       timestamptz,
    deleted_at      timestamptz
);
CREATE INDEX idx_messages_room_created ON messages (room_name, created_at);

CREATE TABLE message_reactions (
    message_id    uuid NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    user_identity text NOT NULL,
    emoji         text NOT NULL,
    PRIMARY KEY (message_id, user_identity, emoji)
);
