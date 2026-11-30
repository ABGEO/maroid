package handler

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/render"
	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/page"
	"github.com/abgeo/maroid/libs/rest/problem"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/jetlovers"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/permission"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

const (
	pathJetLoversConnection = "/jetlovers/connection"
	pathJetLoversFlights    = "/jetlovers/flights"

	kilometresPerMile = 1.609344

	typeJetLoversRefused        = "/problems/dev.maroid.pulse/jetlovers-refused"
	typeJetLoversFailed         = "/problems/dev.maroid.pulse/jetlovers-failed"
	typeJetLoversAccountDiffers = "/problems/dev.maroid.pulse/jetlovers-account-differs"

	emailMin    = 3
	emailMax    = 254
	passwordMax = 200
)

// JetLoversHandler serves the JetLovers connection of the acting user.
type JetLoversHandler struct {
	logger    *slog.Logger
	db        pluginapi.PluginDB
	jetLovers *jetlovers.Service
}

// NewJetLoversHandler creates a JetLoversHandler.
func NewJetLoversHandler(
	logger *slog.Logger,
	db pluginapi.PluginDB,
	service *jetlovers.Service,
) *JetLoversHandler {
	return &JetLoversHandler{logger: logger, db: db, jetLovers: service}
}

// Routes returns the routes of the JetLovers connection.
func (h *JetLoversHandler) Routes() []pluginapi.Route {
	return []pluginapi.Route{
		{
			Method:     http.MethodGet,
			Pattern:    pathJetLoversConnection,
			Handler:    h.GetConnection,
			Permission: permission.CheckinsUse,
		},
		{
			Method:     http.MethodPut,
			Pattern:    pathJetLoversConnection,
			Handler:    h.PutConnection,
			Permission: permission.CheckinsUse,
		},
		{
			Method:     http.MethodDelete,
			Pattern:    pathJetLoversConnection,
			Handler:    h.DeleteConnection,
			Permission: permission.CheckinsUse,
		},
		{
			Method:     http.MethodGet,
			Pattern:    pathJetLoversFlights,
			Handler:    h.ListFlights,
			Permission: permission.CheckinsUse,
		},
	}
}

// airportResponse is an airport of a flight on the wire.
type airportResponse struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	City        *string `json:"city,omitempty"`
	Country     *string `json:"country,omitempty"`
	CountryCode *string `json:"country_code,omitempty"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

type airlineResponse struct {
	Name string  `json:"name"`
	IATA *string `json:"iata,omitempty"`
	ICAO *string `json:"icao,omitempty"`
}

type aircraftResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// flightResponse is one flight on the wire. The list, a location list, and an event
// share it. The date carries no zone.
type flightResponse struct {
	ID           string            `json:"id"`
	Date         string            `json:"date"`
	Departure    airportResponse   `json:"departure"`
	Arrival      airportResponse   `json:"arrival"`
	Airline      *airlineResponse  `json:"airline,omitempty"`
	FlightNumber *int              `json:"flight_number,omitempty"`
	Aircraft     *aircraftResponse `json:"aircraft,omitempty"`
	Registration *string           `json:"registration,omitempty"`
	Seat         *string           `json:"seat,omitempty"`
	DistanceKM   int               `json:"distance_km"`
	Class        *string           `json:"class,omitempty"`
	Reason       *string           `json:"reason,omitempty"`
	SeatType     *string           `json:"seat_type,omitempty"`
}

func newAirportResponse(row model.JetLoversAirport) airportResponse {
	return airportResponse{
		Code:        row.Code,
		Name:        row.Name,
		City:        row.City,
		Country:     row.Country,
		CountryCode: row.CountryCode,
		Latitude:    row.Latitude,
		Longitude:   row.Longitude,
	}
}

func newFlightResponse(row model.JetLoversItem) *flightResponse {
	flight := &flightResponse{
		ID:           row.ID,
		Date:         row.FlownOn.Format(time.DateOnly),
		Departure:    newAirportResponse(row.Departure),
		Arrival:      newAirportResponse(row.Arrival),
		FlightNumber: row.FlightNumber,
		Registration: row.Registration,
		Seat:         row.Seat,
		DistanceKM:   int(math.Round(float64(row.DistanceMiles) * kilometresPerMile)),
		Class:        row.Class,
		Reason:       row.Reason,
		SeatType:     row.SeatType,
	}

	if row.AirlineName != nil {
		flight.Airline = &airlineResponse{
			Name: *row.AirlineName, IATA: row.AirlineIATA, ICAO: row.AirlineICAO,
		}
	}

	if row.AircraftCode != nil && row.AircraftName != nil {
		flight.Aircraft = &aircraftResponse{Code: *row.AircraftCode, Name: *row.AircraftName}
	}

	return flight
}

// title names the flight by its airports and its designator: "TBS → WAW LO722".
func (f *flightResponse) title() string {
	route := f.Departure.Code + " → " + f.Arrival.Code
	if f.Airline == nil || f.FlightNumber == nil {
		return route
	}

	prefix := f.Airline.IATA
	if prefix == nil {
		prefix = f.Airline.ICAO
	}

	if prefix == nil {
		return route
	}

	return route + " " + *prefix + strconv.Itoa(*f.FlightNumber)
}

// ListFlights handles GET /jetlovers/flights: the flights of the acting user, the
// latest date first.
func (h *JetLoversHandler) ListFlights(w http.ResponseWriter, r *http.Request) {
	listEach(
		w,
		r,
		h.logger,
		h.db,
		func(ctx context.Context, tx *sqlx.Tx, seek page.Seek) ([]model.JetLoversItem, error) {
			return repository.NewJetLoversFlight(tx).List(ctx, seek)
		},
		func(row model.JetLoversItem) string { return row.ID },
		newFlightResponse,
	)
}

// jetLoversSignInRequest is the body of a connect. It has no String method, and no
// log line holds it.
type jetLoversSignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (req *jetLoversSignInRequest) validate() []problem.FieldFailure {
	var failures fieldFailures

	if count := len([]rune(req.Email)); count < emailMin || count > emailMax ||
		!strings.Contains(req.Email, "@") {
		failures.add("email", "must hold 3 to 254 characters with an @")
	}

	failures.length("password", req.Password, passwordMax)

	return failures
}

// jetLoversConnectionResponse is the JetLovers connection on the wire. It never holds
// the token.
type jetLoversConnectionResponse struct {
	State    string     `json:"state"`
	SyncedAt *time.Time `json:"synced_at,omitempty"`
	FailedAt *time.Time `json:"failed_at,omitempty"`
	Failure  *string    `json:"failure,omitempty"`
}

// newJetLoversConnectionResponse reads a disconnected row as not connected.
func newJetLoversConnectionResponse(row *model.JetLoversConnection) jetLoversConnectionResponse {
	if row == nil || row.State == model.ConnectionDisconnected {
		return jetLoversConnectionResponse{State: stateNotConnected}
	}

	return jetLoversConnectionResponse{
		State:    string(row.State),
		SyncedAt: inUTC(row.SyncedAt),
		FailedAt: inUTC(row.FailedAt),
		Failure:  row.Failure,
	}
}

// GetConnection answers the JetLovers connection of the acting user.
func (h *JetLoversHandler) GetConnection(w http.ResponseWriter, r *http.Request) {
	row, err := h.jetLovers.Connection(r.Context())
	if err != nil {
		failRead(w, r, h.logger, "failed to read the JetLovers connection", err)

		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, newJetLoversConnectionResponse(row))
}

// PutConnection signs the acting user in at JetLovers with the email and the password
// of the body, and answers the connection.
func (h *JetLoversHandler) PutConnection(w http.ResponseWriter, r *http.Request) {
	var req jetLoversSignInRequest
	if !readBody(w, r, &req) {
		return
	}

	row, err := h.jetLovers.Connect(r.Context(), h.logger, req.Email, req.Password)

	switch {
	case err == nil:
		render.Status(r, http.StatusOK)
		render.JSON(w, r, newJetLoversConnectionResponse(row))
	case errors.Is(err, errs.ErrJetLoversRefused):
		problem.Write(w, r, &problem.Problem{
			Type:   typeJetLoversRefused,
			Title:  "JetLovers refused the email or the password.",
			Status: http.StatusUnprocessableEntity,
		})
	case errors.Is(err, errs.ErrJetLoversAccountDiffers):
		problem.Write(w, r, &problem.Problem{
			Type:   typeJetLoversAccountDiffers,
			Title:  "The JetLovers account differs from the first connection.",
			Status: http.StatusConflict,
			Detail: "Sign in with the JetLovers account that you connected first.",
		})
	case errors.Is(err, errs.ErrJetLoversSource):
		h.logger.WarnContext(r.Context(), "failed to sign in at JetLovers",
			slog.String("user_id", pluginapi.ActingUserFromContext(r.Context())),
			slog.Any("error", err))
		problem.Write(w, r, &problem.Problem{
			Type:   typeJetLoversFailed,
			Title:  "JetLovers did not answer.",
			Status: http.StatusBadGateway,
		})
	default:
		failWrite(w, r, h.logger, "failed to connect JetLovers", err)
	}
}

// DeleteConnection disconnects JetLovers for the acting user.
func (h *JetLoversHandler) DeleteConnection(w http.ResponseWriter, r *http.Request) {
	if err := h.jetLovers.Disconnect(r.Context(), h.logger); err != nil {
		failWrite(w, r, h.logger, "failed to disconnect JetLovers", err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
