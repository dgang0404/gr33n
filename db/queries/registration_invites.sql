-- ============================================================
-- Queries: auth.registration_invites
-- ============================================================

-- name: GetRegistrationInviteByCode :one
SELECT id, code, created_by, expires_at, used_by, used_at, created_at, target_email
FROM auth.registration_invites
WHERE code = $1
FOR UPDATE;

-- name: CreateRegistrationInvite :one
INSERT INTO auth.registration_invites (code, created_by, expires_at, target_email)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: MarkRegistrationInviteUsed :execrows
UPDATE auth.registration_invites
SET used_by = $2, used_at = NOW()
WHERE id = $1 AND used_at IS NULL AND expires_at > NOW();

-- name: ListActiveRegistrationInvites :many
SELECT id, code, created_by, expires_at, used_by, used_at, created_at, target_email
FROM auth.registration_invites
WHERE used_at IS NULL AND expires_at > NOW()
ORDER BY created_at DESC
LIMIT 100;
