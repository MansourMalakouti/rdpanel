-- +goose Up
ALTER TABLE users ADD COLUMN telegram_mfa_enabled INTEGER NOT NULL DEFAULT 0 CHECK (telegram_mfa_enabled IN (0, 1));

-- +goose Down
ALTER TABLE users DROP COLUMN telegram_mfa_enabled;
