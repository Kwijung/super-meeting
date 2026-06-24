CREATE TABLE meetings (
    id         text PRIMARY KEY,
    created_by text NOT NULL,
    title      text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_meetings_created_by ON meetings (created_by, created_at);
