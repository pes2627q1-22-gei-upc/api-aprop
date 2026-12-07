-- name: GetAdminCandidate :one
-- Profile, role and account state of a user, to decide whether it can use the admin webapp (/admin/*).
SELECT u.ID, u.Username, u.Name, u.Email, u.ProfilePicture, u.IsAdmin, s.Name AS account_state
FROM Users u
JOIN AccountStates s ON s.ID = u.AccountState
WHERE u.ID = sqlc.arg(id)::uuid;
