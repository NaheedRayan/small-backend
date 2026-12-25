-- +goose Up
ALTER TABLE posts ADD COLUMN IF NOT EXISTS version integer NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS posts_published_idx ON posts (id) WHERE status = 'published';

-- +goose Down
DROP INDEX IF EXISTS posts_published_idx;
ALTER TABLE posts DROP COLUMN version;
