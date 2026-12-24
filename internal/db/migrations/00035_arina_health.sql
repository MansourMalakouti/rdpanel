-- ArinaDesk: the latest health report of each device.

-- +goose Up
CREATE TABLE arina_health (
    device_rustdesk_id TEXT PRIMARY KEY,
    host TEXT NOT NULL DEFAULT '',
    warnings INTEGER NOT NULL DEFAULT 0,
    problems INTEGER NOT NULL DEFAULT 0,
    checks TEXT NOT NULL,
    updated_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS arina_health;
