-- ============================================================
-- CourseVault: Initial schema
-- Requires: uuid-ossp extension for UUID generation
-- ============================================================

-- ==================== UP ====================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS users (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email      TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL DEFAULT '',
    avatar_url TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);

CREATE TABLE IF NOT EXISTS google_accounts (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    google_id     TEXT NOT NULL UNIQUE,
    email         TEXT NOT NULL,
    access_token  TEXT NOT NULL DEFAULT '',
    refresh_token TEXT NOT NULL DEFAULT '',
    token_expiry  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_google_accounts_user_id ON google_accounts(user_id);

CREATE TABLE IF NOT EXISTS progress (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id       UUID NOT NULL REFERENCES google_accounts(id) ON DELETE CASCADE,
    drive_file_id    TEXT NOT NULL,
    position_seconds INT NOT NULL DEFAULT 0,
    completed        BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_progress_user_file ON progress(user_id, drive_file_id);

CREATE TABLE IF NOT EXISTS notes (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id        UUID NOT NULL REFERENCES google_accounts(id) ON DELETE CASCADE,
    drive_file_id     TEXT NOT NULL,
    timestamp_seconds INT NOT NULL DEFAULT 0,
    content           TEXT NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notes_user_file ON notes(user_id, drive_file_id);

CREATE TABLE IF NOT EXISTS bookmarks (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id        UUID NOT NULL REFERENCES google_accounts(id) ON DELETE CASCADE,
    drive_file_id     TEXT NOT NULL,
    title             TEXT NOT NULL DEFAULT '',
    timestamp_seconds INT NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bookmarks_user_file ON bookmarks(user_id, drive_file_id);


-- ==================== DOWN ====================
-- To rollback, run these statements in reverse order:
--
-- DROP INDEX IF EXISTS idx_bookmarks_user_file;
-- DROP TABLE IF EXISTS bookmarks;
-- DROP INDEX IF EXISTS idx_notes_user_file;
-- DROP TABLE IF EXISTS notes;
-- DROP INDEX IF EXISTS idx_progress_user_file;
-- DROP TABLE IF EXISTS progress;
-- DROP INDEX IF EXISTS idx_google_accounts_user_id;
-- DROP TABLE IF EXISTS google_accounts;
-- DROP INDEX IF EXISTS idx_users_deleted_at;
-- DROP TABLE IF EXISTS users;
-- DROP EXTENSION IF EXISTS "uuid-ossp";
