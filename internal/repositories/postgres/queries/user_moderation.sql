-- Moderation of the users from the admin webapp (US #338, #42) and resolution of the reports (US #44).

-- name: ListUsersForModeration :many
-- Users with their account state, reports and unofficial events. Filters are optional: one user (id), the account
-- state, a pattern (already escaped for LIKE) on the username, the name or the email, and only_reported (users with
-- pending reports against them, the most reported first). Otherwise, by username.
SELECT u.ID, u.Username, u.Name, u.ProfilePicture, u.Email, s.Name AS account_state, u.IsAdmin, u.DateRegistered,
       u.DeactivatedAt, u.DeactivationReason,
       u.DeactivatedBy, d.Username AS deactivator_username, d.Name AS deactivator_name,
       d.ProfilePicture AS deactivator_picture,
       (SELECT COUNT(*) FROM Reports r WHERE r.Type = 'User' AND r.ReportedUser = u.ID AND r.State = 'Pending')::integer AS pending_reports,
       (SELECT COUNT(*) FROM Reports r WHERE r.Type = 'User' AND r.ReportedUser = u.ID AND r.State = 'Accepted')::integer AS accepted_reports,
       (SELECT COUNT(*) FROM UnofficialEvents ue WHERE ue.Creator = u.ID)::integer AS unofficial_events
FROM Users u
JOIN AccountStates s ON s.ID = u.AccountState
LEFT JOIN Users d ON d.ID = u.DeactivatedBy
WHERE (sqlc.narg(id)::uuid IS NULL OR u.ID = sqlc.narg(id)::uuid)
  AND (sqlc.narg(account_state)::varchar IS NULL OR s.Name = sqlc.narg(account_state)::varchar)
  AND (sqlc.narg(pattern)::varchar IS NULL
       OR u.Username ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\'
       OR u.Name ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\'
       OR u.Email ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\')
  AND (NOT sqlc.arg(only_reported)::boolean
       OR EXISTS (SELECT 1 FROM Reports r WHERE r.Type = 'User' AND r.ReportedUser = u.ID AND r.State = 'Pending'))
ORDER BY CASE WHEN sqlc.arg(only_reported)::boolean
              THEN (SELECT COUNT(*) FROM Reports r WHERE r.Type = 'User' AND r.ReportedUser = u.ID AND r.State = 'Pending')
         END DESC,
         lower(u.Username) ASC, u.ID
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;

-- name: CountUsersForModeration :one
-- Number of users that ListUsersForModeration finds with the same filters, without pagination.
SELECT COUNT(*)
FROM Users u
JOIN AccountStates s ON s.ID = u.AccountState
WHERE (sqlc.narg(account_state)::varchar IS NULL OR s.Name = sqlc.narg(account_state)::varchar)
  AND (sqlc.narg(pattern)::varchar IS NULL
       OR u.Username ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\'
       OR u.Name ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\'
       OR u.Email ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\')
  AND (NOT sqlc.arg(only_reported)::boolean
       OR EXISTS (SELECT 1 FROM Reports r WHERE r.Type = 'User' AND r.ReportedUser = u.ID AND r.State = 'Pending'));

-- name: LockUserForModeration :one
-- Firebase account, account state and role of a user, locked until the end of the transaction.
SELECT u.FirebaseUID, s.Name AS account_state, u.IsAdmin
FROM Users u
JOIN AccountStates s ON s.ID = u.AccountState
WHERE u.ID = sqlc.arg(id)::uuid
FOR UPDATE OF u;

-- name: DeactivateUser :exec
-- Desactivat (estatCompte): the account is deactivated by a moderator with a reason.
UPDATE Users
SET AccountState = (SELECT ID FROM AccountStates WHERE Name = 'Deactivated'),
    DeactivatedBy = sqlc.arg(admin)::uuid, DeactivatedAt = now(), DeactivationReason = sqlc.arg(reason)::varchar
WHERE ID = sqlc.arg(id)::uuid;

-- name: ReactivateUser :exec
UPDATE Users
SET AccountState = (SELECT ID FROM AccountStates WHERE Name = 'Active'),
    DeactivatedBy = NULL, DeactivatedAt = NULL, DeactivationReason = NULL
WHERE ID = sqlc.arg(id)::uuid;

-- name: CreateExOfficioUserReport :one
-- DenúnciaUsuari created already Accepted when a moderator deactivates a user without resolving a report (R6, R15).
INSERT INTO Reports (Type, Reporter, ReportedUser, Reason, State, ResolvedBy, DateResolved, Resolution, ExOfficio)
VALUES ('User', sqlc.arg(admin)::uuid, sqlc.arg(user_id)::uuid, sqlc.arg(reason)::varchar, 'Accepted',
        sqlc.arg(admin)::uuid, now(), sqlc.arg(resolution)::varchar, true)
RETURNING ID;

-- name: AcceptPendingUserReports :execrows
-- The pending reports about a deactivated user are accepted by the same moderator (R15).
UPDATE Reports
SET State = 'Accepted', ResolvedBy = sqlc.arg(admin)::uuid, DateResolved = now(), Resolution = sqlc.arg(resolution)::varchar
WHERE Type = 'User' AND ReportedUser = sqlc.arg(user_id)::uuid AND State = 'Pending';

-- name: WithdrawEventsOfDeactivatedUser :many
-- Withdraws the unofficial events of a deactivated user (R7: creator Desactivat), keeping their previous state so a
-- reactivation can restore them.
UPDATE UnofficialEvents
SET PreviousState = State::text, State = 'Withdrawn', WithdrawnByDeactivation = true,
    ReviewStatus = 'Withdrawn', ReviewedBy = sqlc.arg(admin)::uuid, ReviewedAt = now()
WHERE Creator = sqlc.arg(user_id)::uuid AND State <> 'Withdrawn'
RETURNING ID, PreviousState::text AS previous_state;

-- name: RestoreEventsOfReactivatedUser :execrows
-- The events withdrawn by the deactivation get their previous state back and return to the review backlog. The events
-- that a moderator withdrew one by one stay withdrawn.
UPDATE UnofficialEvents
SET State = PreviousState::UnofficialEventState, PreviousState = NULL, WithdrawnByDeactivation = false,
    ReviewStatus = 'Pending', ReviewedBy = NULL, ReviewedAt = NULL
WHERE Creator = sqlc.arg(user_id)::uuid AND WithdrawnByDeactivation;

-- name: ConfirmWithdrawalByDeactivation :execrows
-- A report about an event that the deactivation of its creator withdrew is accepted: the event stays withdrawn for its
-- own sake, so a reactivation of the creator does not restore it (R7, R15).
UPDATE UnofficialEvents
SET PreviousState = NULL, WithdrawnByDeactivation = false, ReviewedBy = sqlc.arg(admin)::uuid, ReviewedAt = now()
WHERE ID = sqlc.arg(event_id)::integer AND WithdrawnByDeactivation;

-- name: GetReportTarget :one
-- What a report is about, read before locking its target.
SELECT r.Type, r.ReportedUser, r.ReportedEvent
FROM Reports r
WHERE r.ID = sqlc.arg(id)::integer;

-- name: LockReportForResolution :one
-- State and target of a report, locked until the end of the transaction. The target (user or event) is locked before,
-- in the same order as the deactivation and the withdrawal, to avoid deadlocks.
SELECT r.Type, r.State, r.ReportedUser, r.ReportedEvent, ue.Creator AS event_creator
FROM Reports r
LEFT JOIN UnofficialEvents ue ON ue.ID = r.ReportedEvent
WHERE r.ID = sqlc.arg(id)::integer
FOR UPDATE OF r;

-- name: ResolveReport :exec
UPDATE Reports
SET State = sqlc.arg(state)::varchar, ResolvedBy = sqlc.arg(admin)::uuid, DateResolved = now(),
    Resolution = sqlc.arg(resolution)::varchar
WHERE ID = sqlc.arg(id)::integer;

-- name: GetUserAccessByFirebaseUID :one
-- Database ID and account state of the user of a Firebase account.
SELECT u.ID, s.Name AS account_state
FROM Users u
JOIN AccountStates s ON s.ID = u.AccountState
WHERE u.FirebaseUID = sqlc.arg(firebase_uid)::varchar;
