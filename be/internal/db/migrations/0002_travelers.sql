CREATE TABLE travelers (
    id             INTEGER PRIMARY KEY,
    email          TEXT    NOT NULL UNIQUE, -- trimmed and lowercased before it gets here
    password_hash  TEXT    NOT NULL,        -- encoded argon2id, parameters included
    guide_language TEXT    NOT NULL,
    created_at     TEXT    NOT NULL
);

-- "token" is not a glossary term: refresh tokens are the auth mechanism of ADR-0007.
-- chain_id groups the tokens one device has refreshed through since it signed in.
-- A used token is kept so that presenting it again can be caught as a copy.
CREATE TABLE refresh_tokens (
    id          INTEGER PRIMARY KEY,
    token_hash  BLOB    NOT NULL UNIQUE,
    traveler_id INTEGER NOT NULL REFERENCES travelers (id) ON DELETE CASCADE,
    chain_id    TEXT    NOT NULL,
    used_at     TEXT,
    expires_at  TEXT    NOT NULL,
    created_at  TEXT    NOT NULL
);

CREATE INDEX refresh_tokens_chain_id ON refresh_tokens (chain_id);
CREATE INDEX refresh_tokens_expires_at ON refresh_tokens (expires_at);
