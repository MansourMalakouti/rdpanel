-- ArinaDesk: what the technician did in a finished connection.

-- +goose Up
CREATE TABLE arina_notes (
    audit_id BIGINT PRIMARY KEY REFERENCES connection_audits (id) ON DELETE CASCADE,
    result TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    ticket TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS arina_notes;
