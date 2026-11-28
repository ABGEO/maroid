BEGIN;

-- A lookup references a value by both columns, so both rows belong to one person.
ALTER TABLE question_values
    ADD CONSTRAINT question_values_user_id_key UNIQUE (user_id, id);

CREATE INDEX question_values_location_idx ON question_values (user_id, occurred_at)
    WHERE type = 'location';

CREATE TABLE places
(
    id           UUID          NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID          NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    cell_lat     NUMERIC(5, 2) NOT NULL CHECK (cell_lat BETWEEN -90 AND 90),
    cell_lng     NUMERIC(6, 2) NOT NULL CHECK (cell_lng BETWEEN -180 AND 180),
    found        BOOLEAN       NOT NULL,
    city         TEXT,
    region       TEXT,
    country      TEXT,
    country_code CHAR(2) CHECK (country_code ~ '^[A-Z]{2}$'),
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT places_user_id_key UNIQUE (user_id, id),
    CONSTRAINT places_cell_key UNIQUE (user_id, cell_lat, cell_lng),
    -- A cell with no place names no part of one.
    CONSTRAINT places_found_check
        CHECK (found OR num_nulls(city, region, country, country_code) = 4)
);

CREATE TABLE day_weathers
(
    id                 UUID          NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id            UUID          NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    cell_lat           NUMERIC(5, 2) NOT NULL CHECK (cell_lat BETWEEN -90 AND 90),
    cell_lng           NUMERIC(6, 2) NOT NULL CHECK (cell_lng BETWEEN -180 AND 180),
    local_date         DATE          NOT NULL,
    temperature_max    NUMERIC(4, 1) NOT NULL,
    temperature_min    NUMERIC(4, 1) NOT NULL,
    temperature_mean   NUMERIC(4, 1) NOT NULL,
    precipitation_mm   NUMERIC(6, 1) NOT NULL CHECK (precipitation_mm >= 0),
    snowfall_cm        NUMERIC(6, 1) NOT NULL CHECK (snowfall_cm >= 0),
    sunshine_hours     NUMERIC(3, 1) NOT NULL CHECK (sunshine_hours BETWEEN 0 AND 24),
    wind_speed_max_kmh NUMERIC(5, 1) NOT NULL CHECK (wind_speed_max_kmh >= 0),
    condition          TEXT          NOT NULL CHECK (condition IN (
        'clear', 'partly_cloudy', 'overcast', 'fog', 'drizzle', 'rain', 'snow', 'thunderstorm'
        )),
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT day_weathers_user_id_key UNIQUE (user_id, id),
    CONSTRAINT day_weathers_cell_day_key UNIQUE (user_id, cell_lat, cell_lng, local_date)
);

CREATE TABLE location_lookups
(
    id                   UUID          NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id              UUID          NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    value_id             UUID          NOT NULL,
    cell_lat             NUMERIC(5, 2) NOT NULL CHECK (cell_lat BETWEEN -90 AND 90),
    cell_lng             NUMERIC(6, 2) NOT NULL CHECK (cell_lng BETWEEN -180 AND 180),
    zone                 TEXT          NOT NULL,
    local_date           DATE          NOT NULL,
    place_state          TEXT          NOT NULL CHECK (place_state IN ('pending', 'done', 'unknown')),
    place_id             UUID,
    place_failures       INTEGER       NOT NULL DEFAULT 0,
    place_failed_since   TIMESTAMPTZ,
    place_next_at        TIMESTAMPTZ   NOT NULL,
    weather_state        TEXT          NOT NULL CHECK (weather_state IN ('pending', 'done', 'unknown')),
    weather_id           UUID,
    weather_failures     INTEGER       NOT NULL DEFAULT 0,
    weather_failed_since TIMESTAMPTZ,
    weather_next_at      TIMESTAMPTZ   NOT NULL,
    created_at           TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT location_lookups_value_key UNIQUE (user_id, value_id),
    CONSTRAINT location_lookups_value_fkey FOREIGN KEY (user_id, value_id)
        REFERENCES question_values (user_id, id) ON DELETE CASCADE,
    -- A place or a day weather that a lookup records is never removed.
    CONSTRAINT location_lookups_place_fkey FOREIGN KEY (user_id, place_id)
        REFERENCES places (user_id, id) ON DELETE RESTRICT,
    CONSTRAINT location_lookups_weather_fkey FOREIGN KEY (user_id, weather_id)
        REFERENCES day_weathers (user_id, id) ON DELETE RESTRICT,
    CONSTRAINT location_lookups_place_check
        CHECK ((place_state = 'done') = (place_id IS NOT NULL)),
    CONSTRAINT location_lookups_weather_check
        CHECK ((weather_state = 'done') = (weather_id IS NOT NULL))
);

CREATE INDEX location_lookups_place_due_idx ON location_lookups (user_id, place_next_at)
    WHERE place_state = 'pending';
CREATE INDEX location_lookups_weather_due_idx ON location_lookups (user_id, weather_next_at)
    WHERE weather_state = 'pending';

CREATE FUNCTION pulse_refuse_update() RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION '% never changes once pulse records it', TG_TABLE_NAME
        USING ERRCODE = 'check_violation';
END;
$$ LANGUAGE plpgsql;

CREATE FUNCTION pulse_lookup_final() RETURNS TRIGGER AS $$
BEGIN
    IF OLD.place_state <> 'pending' AND (NEW.place_state IS DISTINCT FROM OLD.place_state
        OR NEW.place_id IS DISTINCT FROM OLD.place_id) THEN
        RAISE EXCEPTION 'a recorded place never changes' USING ERRCODE = 'check_violation';
    END IF;

    IF OLD.weather_state <> 'pending' AND (NEW.weather_state IS DISTINCT FROM OLD.weather_state
        OR NEW.weather_id IS DISTINCT FROM OLD.weather_id) THEN
        RAISE EXCEPTION 'a recorded day weather never changes' USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- PULSE-INV-005: A place, a day weather, no place, and unknown never change.
CREATE TRIGGER places_frozen
    BEFORE UPDATE ON places
    FOR EACH ROW
EXECUTE FUNCTION pulse_refuse_update();

CREATE TRIGGER day_weathers_frozen
    BEFORE UPDATE ON day_weathers
    FOR EACH ROW
EXECUTE FUNCTION pulse_refuse_update();

CREATE TRIGGER location_lookups_final
    BEFORE UPDATE ON location_lookups
    FOR EACH ROW
EXECUTE FUNCTION pulse_lookup_final();

COMMENT ON TABLE places IS
    'Scoped to a user: the places of the locations of one person, in every workspace.';
COMMENT ON TABLE day_weathers IS
    'Scoped to a user: the day weathers of the locations of one person, in every workspace.';
COMMENT ON TABLE location_lookups IS
    'Scoped to a user: the lookups of the location values of one person, in every workspace.';

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON location_lookups
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

ALTER TABLE places
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE places
    FORCE ROW LEVEL SECURITY;
ALTER TABLE day_weathers
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE day_weathers
    FORCE ROW LEVEL SECURITY;
ALTER TABLE location_lookups
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE location_lookups
    FORCE ROW LEVEL SECURITY;

-- PULSE-INV-007: The place and the day weather of a value are visible to its person alone.
CREATE POLICY places_user_isolation ON places
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

CREATE POLICY day_weathers_user_isolation ON day_weathers
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

CREATE POLICY location_lookups_user_isolation ON location_lookups
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

COMMIT;
