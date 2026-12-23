-- name: CreateGuild :one
INSERT INTO guilds (id, name, description, created_at) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: AddGuildFocusSport :exec
INSERT INTO guild_focus_sports (guild_id, sport_group) VALUES ($1, $2);

-- name: AddGuildMember :exec
INSERT INTO guild_members (guild_id, user_id, role, joined_at) VALUES ($1, $2, $3, $4);

-- name: GetGuildForMember :one
SELECT g.* FROM guilds g
JOIN guild_members gm ON gm.guild_id = g.id AND gm.user_id = $2
WHERE g.id = $1;

-- name: ListGuildsForUser :many
SELECT g.* FROM guilds g
JOIN guild_members gm ON gm.guild_id = g.id AND gm.user_id = $1
ORDER BY g.name, g.id;

-- name: ListGuildFocusSports :many
SELECT * FROM guild_focus_sports WHERE guild_id = ANY(sqlc.arg(guild_ids)::text[]);

-- name: ListGuildMembers :many
SELECT gm.guild_id, gm.user_id, gm.role, u.name AS user_name, u.avatar_url AS user_avatar_url
FROM guild_members gm
JOIN users u ON u.id = gm.user_id AND u.status <> 'banned'
WHERE gm.guild_id = ANY(sqlc.arg(guild_ids)::text[])
ORDER BY gm.joined_at, u.name, gm.user_id;
