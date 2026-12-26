-- +goose Up
-- Guilds sit alongside campaigns until campaigns are converted (expand/contract).
CREATE TABLE guilds (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL
);

CREATE TABLE guild_focus_sports (
    guild_id    TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    sport_group TEXT NOT NULL,
    PRIMARY KEY (guild_id, sport_group)
);

CREATE TABLE guild_members (
    guild_id  TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id   TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role      TEXT NOT NULL CHECK (role IN ('founder','officer','member')),
    joined_at BIGINT NOT NULL,
    PRIMARY KEY (guild_id, user_id)
);

CREATE INDEX idx_guild_members_user ON guild_members(user_id);
-- At most one founder per guild; the service writes exactly one on create.
CREATE UNIQUE INDEX idx_guild_members_founder ON guild_members(guild_id) WHERE role = 'founder';

-- +goose Down
DROP TABLE guild_members;
DROP TABLE guild_focus_sports;
DROP TABLE guilds;
