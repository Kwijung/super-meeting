-- name: CreateMessage :one
INSERT INTO messages (id, room_name, sender_identity, body)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListMessages :many
SELECT * FROM messages
WHERE room_name = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: GetMessage :one
SELECT * FROM messages WHERE id = $1;

-- name: UpdateMessageBody :one
UPDATE messages SET body = $2, edited_at = now()
WHERE id = $1
RETURNING *;

-- name: SoftDeleteMessage :one
UPDATE messages SET deleted_at = now()
WHERE id = $1
RETURNING *;

-- name: AddReaction :exec
INSERT INTO message_reactions (message_id, user_identity, emoji)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: RemoveReaction :exec
DELETE FROM message_reactions
WHERE message_id = $1 AND user_identity = $2 AND emoji = $3;

-- name: ListReactions :many
SELECT * FROM message_reactions WHERE message_id = $1;
