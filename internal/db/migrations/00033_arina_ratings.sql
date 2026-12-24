-- ArinaDesk: one customer rating per finished connection.

-- +goose Up
CREATE TABLE arina_ratings (
    audit_id INTEGER PRIMARY KEY REFERENCES connection_audits (id) ON DELETE CASCADE,
    stars INTEGER NOT NULL,
    reasons TEXT NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS arina_ratings;
