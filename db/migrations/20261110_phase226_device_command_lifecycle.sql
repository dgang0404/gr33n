-- Phase 226 — truthful terminal states for the device command queue.
--   expired: never delivered before its deadline; it was not executed.
--   unknown: claimed by the edge client but never acknowledged; it may or may
--            not have run. A later acknowledgement resolves it.
-- Re-runnable: the constraint is replaced, never duplicated.
ALTER TABLE gr33ncore.device_commands
    DROP CONSTRAINT IF EXISTS device_commands_status_check;
ALTER TABLE gr33ncore.device_commands
    ADD CONSTRAINT device_commands_status_check
    CHECK (status IN ('pending', 'in_progress', 'completed', 'failed', 'cancelled', 'expired', 'unknown'));

-- Reaper lookup for claimed commands that were never acknowledged.
CREATE INDEX IF NOT EXISTS device_commands_in_progress
    ON gr33ncore.device_commands (started_at)
    WHERE status = 'in_progress';
