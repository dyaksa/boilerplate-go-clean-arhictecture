-- gen_random_uuid() is built into PostgreSQL 13+. pgcrypto is only needed on
-- older servers; requesting it here keeps the migration portable.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text        NOT NULL,
    -- AES ciphertext, hex-encoded by encryption-pii's aesx.AES.Value().
    email      text        NOT NULL,
    -- HMAC blind index of the lowercased email. This is the only email form
    -- that is safe to look up by, so it carries the uniqueness constraint.
    email_bidx text        NOT NULL,
    password   text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Unique because full_text_search:"true" hashes the whole email, so one
-- account maps to exactly one blind index. Doubles as the lookup index for
-- GetUserByEmail.
CREATE UNIQUE INDEX IF NOT EXISTS users_email_bidx_key ON users (email_bidx);
