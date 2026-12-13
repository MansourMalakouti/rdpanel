-- +goose Up
ALTER TABLE users DROP CONSTRAINT users_locale_check;

-- +goose Down
UPDATE users SET locale = NULL WHERE locale NOT IN ('en', 'ru', 'de', 'zh');
ALTER TABLE users ADD CONSTRAINT users_locale_check CHECK (locale IS NULL OR locale IN ('en', 'ru', 'de', 'zh'));
