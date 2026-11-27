-- ─────────────────────────────────────────────────────────────────────────────
--  0001_init · up
--  Initial schema: accounts and the posts they write.
-- ─────────────────────────────────────────────────────────────────────────────

-- -----------------------------------------------------------------------------
-- users · one row per registered account
-- -----------------------------------------------------------------------------
CREATE TABLE users (
    id          bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY, -- surrogate key
    handle      text        NOT NULL UNIQUE,                          -- public @name
    token_hash  bytea       NOT NULL UNIQUE,                          -- hashed auth token, never the raw token
    created_at  timestamptz NOT NULL DEFAULT now()                    -- server-set timestamp
);

-- -----------------------------------------------------------------------------
-- posts · short messages written by users
-- -----------------------------------------------------------------------------
CREATE TABLE posts (
    id          bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint      NOT NULL REFERENCES users (id),                          -- author
    body        text        NOT NULL CHECK (char_length(body) BETWEEN 1 AND 280),    -- tweet-sized
    created_at  timestamptz NOT NULL DEFAULT now()
);

-- -----------------------------------------------------------------------------
-- indexes
-- -----------------------------------------------------------------------------
-- Supports "posts by user, newest first" plus keyset pagination on (user_id, id).
CREATE INDEX posts_user_id_id_idx ON posts (user_id, id DESC);
