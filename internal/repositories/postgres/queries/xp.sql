-- name: LockUserXP :exec
SELECT pg_advisory_xact_lock(hashtext(sqlc.arg(user_key)::text));

-- name: InsertXPGain :one
INSERT INTO xp_gains (userid, action, date, points, entity_id)
VALUES (sqlc.arg(user_id)::uuid, sqlc.arg(action)::text, sqlc.arg(gain_date)::date,
        sqlc.arg(points)::integer, sqlc.narg(entity_id)::integer)
ON CONFLICT DO NOTHING
RETURNING points;

-- name: SumUserXP :one
SELECT COALESCE(SUM(points), 0)::integer
FROM xp_gains
WHERE userid = sqlc.arg(user_id)::uuid;

-- name: GetLevelIDForXP :one
SELECT id
FROM levels
WHERE experiencerequired <= sqlc.arg(experience)::integer
ORDER BY experiencerequired DESC
LIMIT 1;

-- name: UpsertUserLevel :exec
INSERT INTO userlevels (userid, level)
VALUES (sqlc.arg(user_id)::uuid, sqlc.arg(level_id)::integer)
ON CONFLICT (userid) DO UPDATE SET level = EXCLUDED.level;

-- name: UpdateUserXPAndLevel :exec
UPDATE users
SET experience = sqlc.arg(experience)::integer, level = sqlc.arg(level_id)::integer
WHERE id = sqlc.arg(user_id)::uuid;

-- name: UpdateUserXP :exec
UPDATE users
SET experience = sqlc.arg(experience)::integer
WHERE id = sqlc.arg(user_id)::uuid;

-- name: ListLevelsByXP :many
SELECT id, name, experiencerequired
FROM levels
ORDER BY experiencerequired;

-- name: CountUserXPGains :one
SELECT COUNT(*)::integer
FROM xp_gains
WHERE userid = sqlc.arg(user_id)::uuid;

-- name: ListUserXPGains :many
SELECT id, action, points, date
FROM xp_gains
WHERE userid = sqlc.arg(user_id)::uuid
ORDER BY date DESC, id DESC
LIMIT sqlc.arg(page_limit)::integer OFFSET sqlc.arg(page_offset)::integer;

-- name: GetUserExperience :one
SELECT experience
FROM users
WHERE id = sqlc.arg(user_id)::uuid;
