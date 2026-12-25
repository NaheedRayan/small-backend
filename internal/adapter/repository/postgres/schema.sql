CREATE TABLE IF NOT EXISTS users (
    id            uuid PRIMARY KEY,
    username      text        NOT NULL,
    email         text        NOT NULL,
    password_hash text        NOT NULL,
    created_at    timestamptz NOT NULL,
    updated_at    timestamptz NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS users_username_key ON users (lower(username));
CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (lower(email));

CREATE TABLE IF NOT EXISTS posts (
    id           uuid PRIMARY KEY,
    title        text        NOT NULL,
    content      text        NOT NULL,
    author_id    uuid        NOT NULL,
    status       text        NOT NULL,
    published_at timestamptz,
    created_at   timestamptz NOT NULL,
    updated_at   timestamptz NOT NULL
);

ALTER TABLE posts ADD COLUMN IF NOT EXISTS version integer NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS posts_published_idx ON posts (id) WHERE status = 'published';

CREATE TABLE IF NOT EXISTS comments (
    id         uuid PRIMARY KEY,
    post_id    uuid        NOT NULL,
    user_id    uuid        NOT NULL,
    content    text        NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS comments_post_idx ON comments (post_id);

CREATE TABLE IF NOT EXISTS likes (
    id         uuid PRIMARY KEY,
    post_id    uuid        NOT NULL,
    user_id    uuid        NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (post_id, user_id)
);

-- One row per login: the live token hash and the spent ones.
CREATE TABLE IF NOT EXISTS sessions (
    family_id  uuid PRIMARY KEY,
    user_id    uuid        NOT NULL,
    current    text        NOT NULL UNIQUE,
    used       text[]      NOT NULL DEFAULT '{}',
    expires_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS sessions_user_idx ON sessions (user_id);
