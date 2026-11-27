-- ─────────────────────────────────────────────────────────────────────────────
--  0001_init · down
--  Roll back the initial schema.
-- ─────────────────────────────────────────────────────────────────────────────

-- Children first: posts holds a foreign key that references users.
DROP TABLE posts;

-- Nothing references users anymore, so it is safe to remove.
DROP TABLE users;
