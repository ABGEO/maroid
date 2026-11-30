package repository

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/rest/page"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	jetLoversItemColumns = `f.id, f.flown_on,
	d.id AS "departure.id", d.code AS "departure.code", d.name AS "departure.name",
	d.city AS "departure.city", d.country AS "departure.country",
	d.country_code AS "departure.country_code",
	d.latitude AS "departure.latitude", d.longitude AS "departure.longitude",
	a.id AS "arrival.id", a.code AS "arrival.code", a.name AS "arrival.name",
	a.city AS "arrival.city", a.country AS "arrival.country",
	a.country_code AS "arrival.country_code",
	a.latitude AS "arrival.latitude", a.longitude AS "arrival.longitude",
	l.name AS airline_name, l.iata AS airline_iata, l.icao AS airline_icao,
	k.code AS aircraft_code, k.name AS aircraft_name,
	f.flight_number, f.registration, f.distance_miles, f.class, f.reason, f.seat_type, f.seat`

	jetLoversItemSource = `jetlovers_flights f
	JOIN jetlovers_airports d ON d.id = f.departure_airport_id
	JOIN jetlovers_airports a ON a.id = f.arrival_airport_id
	LEFT JOIN jetlovers_airlines l ON l.id = f.airline_id
	LEFT JOIN jetlovers_aircraft k ON k.id = f.aircraft_id`
)

// JetLoversFlightRepository defines the data access contract for JetLoversFlight
// entities.
type JetLoversFlightRepository interface {
	Store(ctx context.Context, flights []model.JetLoversFlight) (int, error)
	List(ctx context.Context, seek page.Seek) ([]model.JetLoversItem, error)
	ListRange(ctx context.Context, from, to time.Time, limit int) ([]model.JetLoversItem, error)
	HasAny(ctx context.Context) (bool, error)
}

// JetLoversFlight reads and writes the flights of the acting user, with their airports
// and the shared airlines and aircraft. It writes each row once and never changes it.
type JetLoversFlight struct {
	tx *sqlx.Tx
}

var _ JetLoversFlightRepository = (*JetLoversFlight)(nil)

// NewJetLoversFlight creates a JetLoversFlight repository over the transaction.
func NewJetLoversFlight(tx *sqlx.Tx) *JetLoversFlight {
	return &JetLoversFlight{tx: tx}
}

// Store writes the airline, the aircraft, and the airports of each flight, then the
// flight, and answers the count of flights that it recorded. A row that exists keeps
// its first read, so a flight that the person holds records nothing.
func (r *JetLoversFlight) Store(ctx context.Context, flights []model.JetLoversFlight) (int, error) {
	recorded := 0

	for i := range flights {
		flight := &flights[i]

		if err := r.storeReferences(ctx, flight); err != nil {
			return 0, err
		}

		var airlineID, aircraftID *string
		if flight.Airline != nil {
			airlineID = &flight.Airline.ID
		}

		if flight.Aircraft != nil {
			aircraftID = &flight.Aircraft.ID
		}

		affected, err := execNamed(ctx, r.tx, `
			INSERT INTO jetlovers_flights (
				jetlovers_id, flown_on, departure_airport_id, arrival_airport_id, airline_id,
				aircraft_id, flight_number, registration, distance_miles, class, reason,
				seat_type, seat, entered_at
			)
			VALUES (
				:jetlovers_id, :flown_on, :departure_airport_id, :arrival_airport_id,
				:airline_id, :aircraft_id, :flight_number, :registration, :distance_miles,
				:class, :reason, :seat_type, :seat, :entered_at
			)
			ON CONFLICT ON CONSTRAINT jetlovers_flights_jetlovers_key DO NOTHING;`,
			map[string]any{
				"jetlovers_id":         flight.JetLoversID,
				"flown_on":             flight.FlownOn.Format(time.DateOnly),
				"departure_airport_id": flight.Departure.ID,
				"arrival_airport_id":   flight.Arrival.ID,
				"airline_id":           airlineID,
				"aircraft_id":          aircraftID,
				"flight_number":        flight.FlightNumber,
				"registration":         flight.Registration,
				"distance_miles":       flight.DistanceMiles,
				"class":                flight.Class,
				"reason":               flight.Reason,
				"seat_type":            flight.SeatType,
				"seat":                 flight.Seat,
				"entered_at":           flight.EnteredAt,
			})
		if err != nil {
			return 0, fmt.Errorf("inserting JetLoversFlight: %w", err)
		}

		recorded += int(affected)
	}

	return recorded, nil
}

// List answers one page of the flights, the latest date first.
func (r *JetLoversFlight) List(ctx context.Context, seek page.Seek) ([]model.JetLoversItem, error) {
	condition, order := everyRow, "f.flown_on DESC, f.id DESC"

	const boundary = "(SELECT b.flown_on, b.id FROM jetlovers_flights b WHERE b.id = CAST(:boundary AS uuid))"

	switch {
	case seek.Direction == page.DirectionBackward:
		condition, order = "(f.flown_on, f.id) > "+boundary, "f.flown_on, f.id"
	case seek.Boundary != "":
		condition = "(f.flown_on, f.id) < " + boundary
	}

	var entities []model.JetLoversItem

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT `+jetLoversItemColumns+` FROM `+jetLoversItemSource+`
		WHERE `+condition+`
		ORDER BY `+order+` LIMIT :limit;`,
		map[string]any{paramBoundary: nullable(seek.Boundary), paramLimit: seek.Limit},
	)
	if err != nil {
		return nil, fmt.Errorf("listing JetLoversFlights: %w", err)
	}

	if seek.Direction == page.DirectionBackward {
		slices.Reverse(entities)
	}

	return entities, nil
}

// ListRange answers at most limit flights of the days from the date of from to the
// date of to, both included, the latest first. Only the date of each moment counts.
func (r *JetLoversFlight) ListRange(
	ctx context.Context,
	from time.Time,
	to time.Time,
	limit int,
) ([]model.JetLoversItem, error) {
	var entities []model.JetLoversItem

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT `+jetLoversItemColumns+` FROM `+jetLoversItemSource+`
		WHERE f.flown_on BETWEEN CAST(:from AS date) AND CAST(:to AS date)
		ORDER BY f.flown_on DESC, f.id DESC
		LIMIT :limit;`,
		map[string]any{
			paramFrom:  from.Format(time.DateOnly),
			"to":       to.Format(time.DateOnly),
			paramLimit: limit,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("listing the JetLoversFlights of the range: %w", err)
	}

	return entities, nil
}

// HasAny reports whether the person holds a flight.
func (r *JetLoversFlight) HasAny(ctx context.Context) (bool, error) {
	var found bool

	if err := getNamed(ctx, r.tx, &found,
		"SELECT EXISTS (SELECT 1 FROM jetlovers_flights);", map[string]any{}); err != nil {
		return false, fmt.Errorf("finding a JetLoversFlight: %w", err)
	}

	return found, nil
}

// storeReferences writes the rows that the flight refers to, and sets their ids on
// the flight.
func (r *JetLoversFlight) storeReferences(
	ctx context.Context,
	flight *model.JetLoversFlight,
) error {
	if flight.Airline != nil {
		if err := r.storeAirline(ctx, flight.Airline); err != nil {
			return err
		}
	}

	if flight.Aircraft != nil {
		if err := r.storeAircraft(ctx, flight.Aircraft); err != nil {
			return err
		}
	}

	if err := r.storeAirport(ctx, &flight.Departure); err != nil {
		return err
	}

	return r.storeAirport(ctx, &flight.Arrival)
}

func (r *JetLoversFlight) storeAirline(ctx context.Context, airline *model.JetLoversAirline) error {
	return r.storeOnce(ctx, &airline.ID, `
		INSERT INTO jetlovers_airlines (jetlovers_id, name, iata, icao, country)
		VALUES (:jetlovers_id, :name, :iata, :icao, :country)
		ON CONFLICT ON CONSTRAINT jetlovers_airlines_jetlovers_key DO NOTHING;`,
		"SELECT id FROM jetlovers_airlines WHERE jetlovers_id = :jetlovers_id;",
		airline)
}

func (r *JetLoversFlight) storeAircraft(
	ctx context.Context,
	aircraft *model.JetLoversAircraft,
) error {
	return r.storeOnce(ctx, &aircraft.ID, `
		INSERT INTO jetlovers_aircraft (code, name)
		VALUES (:code, :name)
		ON CONFLICT ON CONSTRAINT jetlovers_aircraft_code_key DO NOTHING;`,
		"SELECT id FROM jetlovers_aircraft WHERE code = :code;",
		aircraft)
}

func (r *JetLoversFlight) storeAirport(ctx context.Context, airport *model.JetLoversAirport) error {
	return r.storeOnce(ctx, &airport.ID, `
		INSERT INTO jetlovers_airports (
			code, name, city, country, country_code, latitude, longitude
		)
		VALUES (:code, :name, :city, :country, :country_code, :latitude, :longitude)
		ON CONFLICT ON CONSTRAINT jetlovers_airports_code_key DO NOTHING;`,
		"SELECT id FROM jetlovers_airports WHERE code = :code;",
		airport)
}

// storeOnce inserts a row that keeps its first read, then reads its id into dest. The
// read is a second statement, so it sees a row that a concurrent sync committed.
func (r *JetLoversFlight) storeOnce(
	ctx context.Context,
	dest *string,
	insert string,
	find string,
	row any,
) error {
	if _, err := execNamed(ctx, r.tx, insert, row); err != nil {
		return fmt.Errorf("storing the %T: %w", row, err)
	}

	if err := getNamed(ctx, r.tx, dest, find, row); err != nil {
		return fmt.Errorf("finding the %T: %w", row, err)
	}

	return nil
}
