BEGIN;

CREATE TABLE health_metrics
(
    id          UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id     UUID        NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    -- PULSE-FR-173: a letter, then up to 31 lowercase letters, digits, or _.
    key         TEXT        NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]{0,31}$'),
    question_id UUID        NOT NULL,
    linked_at   TIMESTAMPTZ NOT NULL,
    received_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- PULSE-INV-019: A key names at most one metric of a person.
    CONSTRAINT health_metrics_key_key UNIQUE (user_id, key),
    -- PULSE-INV-021: A question is fed by at most one metric.
    CONSTRAINT health_metrics_question_key UNIQUE (user_id, question_id),
    -- A question with a value refuses a delete, so the cascade removes only a metric
    -- that never stored a value.
    CONSTRAINT health_metrics_question_fkey FOREIGN KEY (user_id, question_id)
        REFERENCES questions (user_id, id) ON DELETE CASCADE
);

COMMENT ON TABLE health_metrics IS
    'Scoped to a user: the Apple Health metrics of one person, in every workspace.';

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON health_metrics
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

ALTER TABLE health_metrics
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE health_metrics
    FORCE ROW LEVEL SECURITY;

-- PULSE-INV-020: The metrics of a person are visible to that person alone.
CREATE POLICY health_metrics_user_isolation ON health_metrics
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

-- PULSE-INV-018: A question holds at most one Health value for one date, which a
-- Health value stores as 00:00 UTC of the date.
CREATE UNIQUE INDEX question_values_health_day_key
    ON question_values (user_id, question_id, occurred_at)
    WHERE source = 'apple_health';

COMMIT;
