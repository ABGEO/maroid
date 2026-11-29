BEGIN;

CREATE TABLE swarm_categories
(
    id          UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    swarm_id    TEXT        NOT NULL CHECK (char_length(swarm_id) BETWEEN 1 AND 64),
    code        INTEGER,
    name        TEXT        NOT NULL,
    plural_name TEXT,
    short_name  TEXT,
    icon_prefix TEXT,
    icon_suffix TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT swarm_categories_swarm_key UNIQUE (swarm_id)
);

CREATE TABLE swarm_connections
(
    id            UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id       UUID        NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    swarm_user_id TEXT        NOT NULL,
    state         TEXT        NOT NULL CHECK (state IN ('connected', 'needs_reconnect', 'disconnected')),
    connected_at  TIMESTAMPTZ NOT NULL,
    synced_at     TIMESTAMPTZ,
    failed_at     TIMESTAMPTZ,
    failure       TEXT CHECK (char_length(failure) <= 200),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT swarm_connections_user_key UNIQUE (user_id),
    CONSTRAINT swarm_connections_failed_check CHECK ((failed_at IS NULL) = (failure IS NULL))
);

CREATE TABLE swarm_venues
(
    id           UUID             NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID             NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    swarm_id     TEXT             NOT NULL,
    name         TEXT             NOT NULL,
    category_id  TEXT REFERENCES swarm_categories (swarm_id) ON DELETE RESTRICT,
    latitude     DOUBLE PRECISION NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude    DOUBLE PRECISION NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    city         TEXT,
    region       TEXT,
    country      TEXT,
    country_code CHAR(2) CHECK (country_code ~ '^[A-Z]{2}$'),
    created_at   TIMESTAMPTZ      NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ      NOT NULL DEFAULT now(),
    CONSTRAINT swarm_venues_user_id_key UNIQUE (user_id, id),
    CONSTRAINT swarm_venues_swarm_key UNIQUE (user_id, swarm_id)
);

CREATE TABLE swarm_checkins
(
    id             UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id        UUID        NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    swarm_id       TEXT        NOT NULL,
    venue_id       UUID        NOT NULL,
    occurred_at    TIMESTAMPTZ NOT NULL,
    offset_minutes SMALLINT    NOT NULL CHECK (offset_minutes BETWEEN -720 AND 840),
    shout          TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT swarm_checkins_user_id_key UNIQUE (user_id, id),
    -- PULSE-INV-010: One Swarm check-in records once for its person.
    CONSTRAINT swarm_checkins_swarm_key UNIQUE (user_id, swarm_id),
    CONSTRAINT swarm_checkins_venue_fkey FOREIGN KEY (user_id, venue_id)
        REFERENCES swarm_venues (user_id, id) ON DELETE RESTRICT
);

CREATE TABLE swarm_lookups
(
    id                   UUID          NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id              UUID          NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    checkin_id           UUID          NOT NULL,
    cell_lat             NUMERIC(5, 2) NOT NULL CHECK (cell_lat BETWEEN -90 AND 90),
    cell_lng             NUMERIC(6, 2) NOT NULL CHECK (cell_lng BETWEEN -180 AND 180),
    zone                 TEXT          NOT NULL,
    local_date           DATE          NOT NULL,
    weather_state        TEXT          NOT NULL CHECK (weather_state IN ('pending', 'done', 'unknown')),
    weather_id           UUID,
    weather_failures     INTEGER       NOT NULL DEFAULT 0,
    weather_failed_since TIMESTAMPTZ,
    weather_next_at      TIMESTAMPTZ   NOT NULL,
    created_at           TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT swarm_lookups_checkin_key UNIQUE (user_id, checkin_id),
    CONSTRAINT swarm_lookups_checkin_fkey FOREIGN KEY (user_id, checkin_id)
        REFERENCES swarm_checkins (user_id, id) ON DELETE CASCADE,
    CONSTRAINT swarm_lookups_weather_fkey FOREIGN KEY (user_id, weather_id)
        REFERENCES day_weathers (user_id, id) ON DELETE RESTRICT,
    CONSTRAINT swarm_lookups_weather_check
        CHECK ((weather_state = 'done') = (weather_id IS NOT NULL))
);

CREATE INDEX swarm_venues_category_idx ON swarm_venues (category_id);
CREATE INDEX swarm_checkins_occurred_idx ON swarm_checkins (user_id, occurred_at, id);
CREATE INDEX swarm_lookups_weather_due_idx ON swarm_lookups (user_id, weather_next_at)
    WHERE weather_state = 'pending';

CREATE FUNCTION pulse_swarm_connection_fixed() RETURNS TRIGGER AS $$
BEGIN
    IF NEW.connected_at IS DISTINCT FROM OLD.connected_at
        OR NEW.swarm_user_id IS DISTINCT FROM OLD.swarm_user_id THEN
        RAISE EXCEPTION 'the first connection and its Swarm account never change'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE FUNCTION pulse_swarm_lookup_final() RETURNS TRIGGER AS $$
BEGIN
    IF OLD.weather_state <> 'pending' AND (NEW.weather_state IS DISTINCT FROM OLD.weather_state
        OR NEW.weather_id IS DISTINCT FROM OLD.weather_id) THEN
        RAISE EXCEPTION 'a recorded day weather never changes' USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER swarm_connections_fixed
    BEFORE UPDATE ON swarm_connections
    FOR EACH ROW
EXECUTE FUNCTION pulse_swarm_connection_fixed();

CREATE TRIGGER swarm_checkins_frozen
    BEFORE UPDATE ON swarm_checkins
    FOR EACH ROW
EXECUTE FUNCTION pulse_refuse_update();

-- PULSE-INV-005: The day weather of a Swarm check-in, and unknown, never change.
CREATE TRIGGER swarm_lookups_final
    BEFORE UPDATE ON swarm_lookups
    FOR EACH ROW
EXECUTE FUNCTION pulse_swarm_lookup_final();

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON swarm_categories
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON swarm_connections
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON swarm_venues
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON swarm_lookups
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE swarm_categories IS
    'Shared: the venue categories that Swarm names. A category names no person, and two people who visit one kind of venue read the same row.';
COMMENT ON TABLE swarm_connections IS
    'Scoped to a user: the Swarm account of one person, in every workspace.';
COMMENT ON TABLE swarm_venues IS
    'Scoped to a user: the venues of the Swarm check-ins of one person, in every workspace.';
COMMENT ON TABLE swarm_checkins IS
    'Scoped to a user: the Swarm check-ins of one person, in every workspace.';
COMMENT ON TABLE swarm_lookups IS
    'Scoped to a user: the day weather lookups of the Swarm check-ins of one person, in every workspace.';

ALTER TABLE swarm_connections
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE swarm_connections
    FORCE ROW LEVEL SECURITY;
ALTER TABLE swarm_venues
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE swarm_venues
    FORCE ROW LEVEL SECURITY;
ALTER TABLE swarm_checkins
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE swarm_checkins
    FORCE ROW LEVEL SECURITY;
ALTER TABLE swarm_lookups
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE swarm_lookups
    FORCE ROW LEVEL SECURITY;

-- PULSE-INV-011: The Swarm data of a person is visible to that person alone.
CREATE POLICY swarm_connections_user_isolation ON swarm_connections
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

CREATE POLICY swarm_venues_user_isolation ON swarm_venues
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

CREATE POLICY swarm_checkins_user_isolation ON swarm_checkins
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

CREATE POLICY swarm_lookups_user_isolation ON swarm_lookups
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

COMMIT;
