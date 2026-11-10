ALTER TABLE auth.registration_invites
    ADD COLUMN IF NOT EXISTS target_email TEXT;