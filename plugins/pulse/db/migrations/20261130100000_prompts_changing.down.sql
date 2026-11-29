BEGIN;

UPDATE prompts p
SET state = CASE
    WHEN EXISTS (SELECT 1 FROM question_values v WHERE v.prompt_id = p.id) THEN 'answered'
    ELSE 'skipped'
END
WHERE p.state = 'changing';

DROP INDEX prompts_changing_idx;

ALTER TABLE prompts
    DROP CONSTRAINT prompts_state_check,
    ADD CONSTRAINT prompts_state_check
        CHECK (state IN ('pending', 'waiting', 'answered', 'skipped', 'expired'));

COMMIT;
