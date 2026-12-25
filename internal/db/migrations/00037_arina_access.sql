-- ArinaDesk: time limited access granted by customers.

-- +goose Up
CREATE TABLE arina_access (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    device_rustdesk_id TEXT NOT NULL,
    password TEXT NOT NULL,
    granted_at INTEGER NOT NULL,
    until_at INTEGER NOT NULL,
    revoked_at INTEGER NULL
);

-- +goose Down
DROP TABLE IF EXISTS arina_access;
