-- name: GetUserActiveBadge :one
SELECT activebadge
FROM Users
WHERE id = sqlc.arg(id)::uuid;

-- name: SetUserActiveBadge :execrows
UPDATE Users
SET activebadge = sqlc.narg(active_badge)::integer
WHERE id = sqlc.arg(id)::uuid;
