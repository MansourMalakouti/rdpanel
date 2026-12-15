-- +goose Up
ALTER TABLE users ADD COLUMN telegram_id TEXT;
ALTER TABLE users ADD COLUMN telegram_username TEXT;
CREATE UNIQUE INDEX ux_users_telegram_id ON users (telegram_id) WHERE telegram_id IS NOT NULL AND telegram_id <> '';

-- +goose Down
DROP INDEX IF EXISTS ux_users_telegram_id;
ALTER TABLE users DROP COLUMN telegram_username;
ALTER TABLE users DROP COLUMN telegram_id;
