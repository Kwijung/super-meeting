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

-- name: CreateRecording :one
INSERT INTO recordings (id, room_name, egress_id, started_by)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetRecordingByEgressID :one
SELECT * FROM recordings WHERE egress_id = $1;

-- name: GetRecording :one
SELECT * FROM recordings WHERE id = $1;

-- name: ListRecordingsByRoom :many
SELECT * FROM recordings WHERE room_name = $1 ORDER BY started_at DESC;

-- name: SetRecordingStatus :one
UPDATE recordings SET status = $2 WHERE id = $1 RETURNING *;

-- name: CompleteRecording :one
UPDATE recordings
SET status = $2, storage_key = $3, duration_seconds = $4, size_bytes = $5, ended_at = now()
WHERE egress_id = $1
RETURNING *;

-- name: CountActiveByRoom :one
SELECT count(*) FROM recordings WHERE room_name = $1 AND status IN ('active', 'stopping');

-- name: CreateMeeting :one
INSERT INTO meetings (id, created_by, title)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetMeeting :one
SELECT * FROM meetings WHERE id = $1;

-- name: ListMeetingsByHost :many
SELECT * FROM meetings WHERE created_by = $1 ORDER BY created_at DESC;
