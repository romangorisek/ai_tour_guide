-- Travelers who signed up before Verify Email existed count as Verified, so the
-- cleanup of Unverified Travelers after 7 days doesn't delete them.
ALTER TABLE travelers ADD COLUMN verified_at TEXT;
UPDATE travelers SET verified_at = created_at;

CREATE INDEX travelers_unverified_created_at ON travelers (created_at) WHERE verified_at IS NULL;

-- A used link is kept, so that opening it again can say it was used.
CREATE TABLE verification_links (
    id          INTEGER PRIMARY KEY,
    secret_hash BLOB    NOT NULL UNIQUE,
    traveler_id INTEGER NOT NULL REFERENCES travelers (id) ON DELETE CASCADE,
    used_at     TEXT,
    expires_at  TEXT    NOT NULL,
    created_at  TEXT    NOT NULL
);

CREATE INDEX verification_links_traveler_id ON verification_links (traveler_id);
