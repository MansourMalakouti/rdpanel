-- ArinaDesk: announcement banners shown by the client.

-- +goose Up
CREATE TABLE arina_banners (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL DEFAULT '',
    mime TEXT NOT NULL,
    image BLOB NOT NULL,
    active INTEGER NOT NULL DEFAULT 1,
    starts_at INTEGER NULL,
    ends_at INTEGER NULL,
    created_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS arina_banners;
