-- ============================================================
-- Queries: gr33ncore.device_commands (Phase 39 WS1)
-- ============================================================

-- name: EnqueueDeviceCommand :one
INSERT INTO gr33ncore.device_commands (
    device_id, farm_id, command_type, payload,
    source, actuator_id, schedule_id, rule_id, program_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetNextDeviceCommand :one
-- Returns the oldest deliverable pending command for a device and marks it
-- in_progress atomically. A command older than ttl_seconds is never delivered
-- (0 disables the deadline); ExpireStaleDeviceCommands records it as expired.
UPDATE gr33ncore.device_commands
SET status = 'in_progress', started_at = NOW()
WHERE id = (
    SELECT q.id FROM gr33ncore.device_commands q
    WHERE q.device_id = sqlc.arg(device_id) AND q.status = 'pending'
      AND (sqlc.arg(ttl_seconds)::bigint <= 0
           OR q.created_at >= NOW() - make_interval(secs => sqlc.arg(ttl_seconds)::bigint))
    ORDER BY q.created_at ASC, q.id ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: AckDeviceCommand :one
-- Edge client: records the outcome of a command it claimed. Scoped to the
-- claiming device; only a claimed (or unresolved) command can be acknowledged.
UPDATE gr33ncore.device_commands
SET status = sqlc.arg(status), completed_at = NOW(), result = sqlc.arg(result)
WHERE id = sqlc.arg(id)
  AND device_id = sqlc.arg(device_id)
  AND status IN ('in_progress', 'unknown')
RETURNING *;

-- name: GetDeviceCommandForDevice :one
SELECT * FROM gr33ncore.device_commands
WHERE id = sqlc.arg(id) AND device_id = sqlc.arg(device_id);

-- name: ExpireStaleDeviceCommands :many
-- Marks undelivered commands past their deadline as expired. They were never
-- handed to an edge client, so they did not run. Pass NULL to cover all devices.
UPDATE gr33ncore.device_commands
SET status = 'expired', completed_at = NOW(),
    result = jsonb_build_object('reason', 'not_delivered_before_deadline')
WHERE status = 'pending'
  AND (sqlc.narg(device_id)::bigint IS NULL OR device_id = sqlc.narg(device_id)::bigint)
  AND created_at < NOW() - make_interval(secs => sqlc.arg(ttl_seconds)::bigint)
RETURNING *;

-- name: MarkUnacknowledgedDeviceCommandsUnknown :many
-- A claimed command with no acknowledgement has an uncertain outcome: it may
-- have run. It is never re-queued; a late acknowledgement can still resolve it.
UPDATE gr33ncore.device_commands
SET status = 'unknown', completed_at = NOW(),
    result = jsonb_build_object('reason', 'claimed_without_acknowledgement')
WHERE status = 'in_progress'
  AND started_at < NOW() - make_interval(secs => sqlc.arg(timeout_seconds)::bigint)
RETURNING *;

-- name: ListDeviceCommands :many
-- Operator JWT: list commands for a device with optional status filter.
-- Pass NULL for status to get all.
SELECT * FROM gr33ncore.device_commands
WHERE device_id = $1
  AND ($2::text IS NULL OR status = $2)
ORDER BY created_at DESC
LIMIT 100;

-- name: ListDeviceCommandsByFarm :many
-- List all commands for a farm for dashboard / ops view.
SELECT * FROM gr33ncore.device_commands
WHERE farm_id = $1
  AND ($2::text IS NULL OR status = $2)
ORDER BY created_at DESC
LIMIT 100;

-- name: CancelDeviceCommand :one
-- Cancel a pending command (operator or worker safety valve). Scoped to the
-- device so a command id from another device or farm is never touched.
UPDATE gr33ncore.device_commands
SET status = 'cancelled', completed_at = NOW()
WHERE id = sqlc.arg(id) AND device_id = sqlc.arg(device_id) AND status = 'pending'
RETURNING *;

-- name: ClearTerminalCommandMirror :exec
-- The single legacy slot may already belong to a newer command.
UPDATE gr33ncore.devices d
SET config = d.config - 'pending_command', updated_at = NOW()
FROM gr33ncore.device_commands c
WHERE c.id = sqlc.arg(command_id) AND d.id = c.device_id
  AND d.config->'pending_command' = c.payload
  AND NOT EXISTS (
    SELECT 1 FROM gr33ncore.device_commands newer
    WHERE newer.device_id = d.id AND newer.id > c.id
      AND newer.payload = c.payload AND newer.status IN ('pending', 'in_progress')
  );

-- name: CountPendingCommandsByDevice :one
SELECT COUNT(*)::bigint AS cnt
FROM gr33ncore.device_commands
WHERE device_id = $1 AND status IN ('pending', 'in_progress');

-- name: CountPendingCommandsByFarm :many
-- Aggregate queue depth per device for a farm (Dashboard chip, Phase 41 WS1).
SELECT device_id, COUNT(*)::bigint AS cnt
FROM gr33ncore.device_commands
WHERE farm_id = $1 AND status IN ('pending', 'in_progress')
GROUP BY device_id
ORDER BY device_id;
