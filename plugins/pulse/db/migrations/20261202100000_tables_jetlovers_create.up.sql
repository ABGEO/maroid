BEGIN;

CREATE TABLE jetlovers_airlines
(
    id           UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    jetlovers_id INTEGER     NOT NULL CHECK (jetlovers_id > 0),
    name         TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    iata         TEXT CHECK (iata ~ '^[A-Z0-9]{2}$'),
    icao         TEXT CHECK (icao ~ '^[A-Z]{3}$'),
    country      TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT jetlovers_airlines_jetlovers_key UNIQUE (jetlovers_id)
);

CREATE TABLE jetlovers_aircraft
(
    id         UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    code       TEXT        NOT NULL CHECK (code ~ '^[A-Z0-9]{2,4}$'),
    name       TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT jetlovers_aircraft_code_key UNIQUE (code)
);

CREATE TABLE jetlovers_connections
(
    id                UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id           UUID        NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    jetlovers_user_id BIGINT      NOT NULL CHECK (jetlovers_user_id > 0),
    state             TEXT        NOT NULL CHECK (state IN ('connected', 'needs_reconnect', 'disconnected')),
    connected_at      TIMESTAMPTZ NOT NULL,
    synced_at         TIMESTAMPTZ,
    failed_at         TIMESTAMPTZ,
    failure           TEXT CHECK (char_length(failure) <= 200),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT jetlovers_connections_user_key UNIQUE (user_id),
    CONSTRAINT jetlovers_connections_failed_check CHECK ((failed_at IS NULL) = (failure IS NULL))
);

CREATE TABLE jetlovers_airports
(
    id           UUID             NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID             NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    code         CHAR(3)          NOT NULL CHECK (code ~ '^[A-Z0-9]{3}$'),
    name         TEXT             NOT NULL,
    city         TEXT,
    country      TEXT,
    country_code CHAR(2) CHECK (country_code ~ '^[A-Z]{2}$'),
    latitude     DOUBLE PRECISION NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude    DOUBLE PRECISION NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    created_at   TIMESTAMPTZ      NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ      NOT NULL DEFAULT now(),
    CONSTRAINT jetlovers_airports_user_id_key UNIQUE (user_id, id),
    CONSTRAINT jetlovers_airports_code_key UNIQUE (user_id, code)
);

CREATE TABLE jetlovers_flights
(
    id                   UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id              UUID        NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid
        REFERENCES public.users (id),
    jetlovers_id         BIGINT      NOT NULL CHECK (jetlovers_id > 0),
    flown_on             DATE        NOT NULL,
    departure_airport_id UUID        NOT NULL,
    arrival_airport_id   UUID        NOT NULL,
    airline_id           UUID REFERENCES jetlovers_airlines (id) ON DELETE RESTRICT,
    aircraft_id          UUID REFERENCES jetlovers_aircraft (id) ON DELETE RESTRICT,
    flight_number        INTEGER CHECK (flight_number BETWEEN 1 AND 99999),
    registration         TEXT CHECK (char_length(registration) BETWEEN 1 AND 16),
    distance_miles       INTEGER     NOT NULL CHECK (distance_miles >= 0),
    class                TEXT CHECK (class IN ('economy', 'premium_economy', 'business',
                                               'first', 'private_jet', 'pilot', 'crew')),
    reason               TEXT CHECK (reason IN ('leisure', 'business', 'crew', 'pilot')),
    seat_type            TEXT CHECK (seat_type IN ('window', 'middle', 'aisle', 'pilot', 'jumpseat')),
    seat                 TEXT CHECK (char_length(seat) BETWEEN 1 AND 16),
    entered_at           TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT jetlovers_flights_user_id_key UNIQUE (user_id, id),
    -- PULSE-INV-013: One flight of JetLovers holds one row for a person.
    CONSTRAINT jetlovers_flights_jetlovers_key UNIQUE (user_id, jetlovers_id),
    -- PULSE-INV-014: A flight refers to the airports of its own person.
    CONSTRAINT jetlovers_flights_departure_fkey FOREIGN KEY (user_id, departure_airport_id)
        REFERENCES jetlovers_airports (user_id, id) ON DELETE RESTRICT,
    CONSTRAINT jetlovers_flights_arrival_fkey FOREIGN KEY (user_id, arrival_airport_id)
        REFERENCES jetlovers_airports (user_id, id) ON DELETE RESTRICT
);

CREATE INDEX jetlovers_flights_flown_idx ON jetlovers_flights (user_id, flown_on, id);
CREATE INDEX jetlovers_flights_departure_idx ON jetlovers_flights (user_id, departure_airport_id);
CREATE INDEX jetlovers_flights_arrival_idx ON jetlovers_flights (user_id, arrival_airport_id);
CREATE INDEX jetlovers_flights_airline_idx ON jetlovers_flights (airline_id);
CREATE INDEX jetlovers_flights_aircraft_idx ON jetlovers_flights (aircraft_id);

CREATE FUNCTION pulse_jetlovers_connection_fixed() RETURNS TRIGGER AS $$
BEGIN
    IF NEW.connected_at IS DISTINCT FROM OLD.connected_at
        OR NEW.jetlovers_user_id IS DISTINCT FROM OLD.jetlovers_user_id THEN
        RAISE EXCEPTION 'the first connection and its JetLovers account never change'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER jetlovers_connections_fixed
    BEFORE UPDATE ON jetlovers_connections
    FOR EACH ROW
EXECUTE FUNCTION pulse_jetlovers_connection_fixed();

-- PULSE-INV-013: A recorded flight, and the rows it refers to, never change.
CREATE TRIGGER jetlovers_airlines_frozen
    BEFORE UPDATE ON jetlovers_airlines
    FOR EACH ROW
EXECUTE FUNCTION pulse_refuse_update();

CREATE TRIGGER jetlovers_aircraft_frozen
    BEFORE UPDATE ON jetlovers_aircraft
    FOR EACH ROW
EXECUTE FUNCTION pulse_refuse_update();

CREATE TRIGGER jetlovers_airports_frozen
    BEFORE UPDATE ON jetlovers_airports
    FOR EACH ROW
EXECUTE FUNCTION pulse_refuse_update();

CREATE TRIGGER jetlovers_flights_frozen
    BEFORE UPDATE ON jetlovers_flights
    FOR EACH ROW
EXECUTE FUNCTION pulse_refuse_update();

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON jetlovers_connections
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

COMMENT ON TABLE jetlovers_airlines IS
    'Shared: the airlines that JetLovers names. An airline names no person, and two people who fly one airline read the same row.';
COMMENT ON TABLE jetlovers_aircraft IS
    'Shared: the aircraft types that JetLovers names. A type names no person, and two people who fly one type read the same row.';
COMMENT ON TABLE jetlovers_connections IS
    'Scoped to a user: the JetLovers account of one person, in every workspace.';
COMMENT ON TABLE jetlovers_airports IS
    'Scoped to a user: the airports of the flights of one person, in every workspace.';
COMMENT ON TABLE jetlovers_flights IS
    'Scoped to a user: the flights of one person, in every workspace.';

ALTER TABLE jetlovers_connections
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE jetlovers_connections
    FORCE ROW LEVEL SECURITY;
ALTER TABLE jetlovers_airports
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE jetlovers_airports
    FORCE ROW LEVEL SECURITY;
ALTER TABLE jetlovers_flights
    ENABLE ROW LEVEL SECURITY;
ALTER TABLE jetlovers_flights
    FORCE ROW LEVEL SECURITY;

-- PULSE-INV-015: The flights and the airports of a person are visible to that person alone.
CREATE POLICY jetlovers_connections_user_isolation ON jetlovers_connections
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

CREATE POLICY jetlovers_airports_user_isolation ON jetlovers_airports
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

CREATE POLICY jetlovers_flights_user_isolation ON jetlovers_flights
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

COMMIT;
