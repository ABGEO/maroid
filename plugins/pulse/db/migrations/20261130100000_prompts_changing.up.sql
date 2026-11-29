BEGIN;

ALTER TABLE prompts
    DROP CONSTRAINT prompts_state_check,
    ADD CONSTRAINT prompts_state_check
        CHECK (state IN ('pending', 'waiting', 'answered', 'skipped', 'expired', 'changing'));

-- A round holds at most one changing prompt, so two presses of Change race here.
CREATE UNIQUE INDEX prompts_changing_idx ON prompts (user_id, round_id)
    WHERE state = 'changing';

COMMIT;
