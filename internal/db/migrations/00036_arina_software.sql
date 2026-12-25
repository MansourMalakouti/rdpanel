-- ArinaDesk: installed software of each device and how it changed.

-- +goose Up
CREATE TABLE arina_software (
    device_rustdesk_id TEXT PRIMARY KEY,
    host TEXT NOT NULL DEFAULT '',
    os TEXT NOT NULL DEFAULT '',
    items TEXT NOT NULL,
    updated_at INTEGER NOT NULL
);
CREATE TABLE arina_software_changes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    device_rustdesk_id TEXT NOT NULL,
    name TEXT NOT NULL,
    old_version TEXT NULL,
    new_version TEXT NULL,
    at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS arina_software_changes;
DROP TABLE IF EXISTS arina_software;
