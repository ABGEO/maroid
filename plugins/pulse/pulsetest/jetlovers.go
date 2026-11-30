package pulsetest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

// The JetLovers account of Nina, and the flights of the scenarios.
const (
	NinaJetLoversID   = 501
	JetLoversPassword = "s3cret"
	JetLoversToken    = "t0ken"
	NinaEmail         = "nina@example.com"

	FlightAID = 9001
	FlightBID = 9002
	FlightCID = 9003

	lotID          = 77
	milesTBSToWAW  = 1300
	milesWAWToAMS  = 680
	milesAMSToTBS  = 1950
	manyFlightsIDs = 10_000
	memberCode     = "code"
	memberName     = "name"
)

// Airport answers the airport of the code: TBS, WAW, or AMS.
func Airport(code string) model.JetLoversAirport {
	type place struct {
		name, city, country, countryCode string
		latitude, longitude              float64
	}

	places := map[string]place{
		"TBS": {"Tbilisi International", "Tbilisi", "Georgia", "GE", 41.669167, 44.954722},
		"WAW": {"Warsaw Chopin", "Warsaw", "Poland", "PL", 52.165833, 20.967222},
		"AMS": {"Amsterdam Schiphol", "Amsterdam", "Netherlands", "NL", 52.308056, 4.764167},
	}

	found, known := places[code]
	if !known {
		panic("pulsetest: no airport " + code)
	}

	return model.JetLoversAirport{
		Code: code, Name: found.name, City: &found.city, Country: &found.country,
		CountryCode: &found.countryCode, Latitude: found.latitude, Longitude: found.longitude,
	}
}

// LOT answers the airline of the scenarios.
func LOT() *model.JetLoversAirline {
	iata, icao, country := "LO", "LOT", "Poland"

	return &model.JetLoversAirline{
		JetLoversID: lotID,
		Name:        "LOT Polish Airlines",
		IATA:        &iata,
		ICAO:        &icao,
		Country:     &country,
	}
}

// E195 answers the aircraft type of the scenarios.
func E195() *model.JetLoversAircraft {
	return &model.JetLoversAircraft{Code: "E195", Name: "Embraer 195"}
}

// FlightA answers flight A in full: TBS to WAW on 2026-03-04, LOT 722, an E195.
func FlightA() model.JetLoversFlight {
	number, class, reason, seatType, seat := 722, model.FlightClassEconomy,
		model.FlightReasonLeisure, model.SeatTypeWindow, "12A"
	entered := time.Date(2026, time.March, 5, 8, 0, 0, 0, time.UTC)

	return model.JetLoversFlight{
		JetLoversID:   FlightAID,
		FlownOn:       time.Date(2026, time.March, 4, 0, 0, 0, 0, time.UTC),
		Departure:     Airport("TBS"),
		Arrival:       Airport("WAW"),
		Airline:       LOT(),
		Aircraft:      E195(),
		FlightNumber:  &number,
		DistanceMiles: milesTBSToWAW,
		Class:         &class,
		Reason:        &reason,
		SeatType:      &seatType,
		Seat:          &seat,
		EnteredAt:     &entered,
	}
}

// FlightB answers flight B: WAW to AMS on 2026-03-08, LOT 267, with no aircraft, no
// seat, and no class.
func FlightB() model.JetLoversFlight {
	number := 267

	return model.JetLoversFlight{
		JetLoversID:   FlightBID,
		FlownOn:       time.Date(2026, time.March, 8, 0, 0, 0, 0, time.UTC),
		Departure:     Airport("WAW"),
		Arrival:       Airport("AMS"),
		Airline:       LOT(),
		FlightNumber:  &number,
		DistanceMiles: milesWAWToAMS,
	}
}

// FlightC answers flight C: AMS to TBS on 2026-03-10, with no airline.
func FlightC() model.JetLoversFlight {
	return model.JetLoversFlight{
		JetLoversID:   FlightCID,
		FlownOn:       time.Date(2026, time.March, 10, 0, 0, 0, 0, time.UTC),
		Departure:     Airport("AMS"),
		Arrival:       Airport("TBS"),
		DistanceMiles: milesAMSToTBS,
	}
}

// StoreFlights records the flights of the user, as a sync does, and answers the count
// that it recorded.
func StoreFlights(
	t *testing.T,
	database pluginapi.PluginDB,
	user string,
	flights ...model.JetLoversFlight,
) int {
	t.Helper()

	var recorded int

	require.NoError(t, database.WithTx(ActingAs(user), func(tx *sqlx.Tx) error {
		var err error

		recorded, err = repository.NewJetLoversFlight(tx).Store(t.Context(), flights)
		if err != nil {
			return fmt.Errorf("storing the flights: %w", err)
		}

		return nil
	}))

	return recorded
}

// JetLoversPageSize is the count of flights in one page of JetLovers.
const JetLoversPageSize = 20

// JetLoversRequest is one request that the fake JetLovers received.
type JetLoversRequest struct {
	Method        string
	Path          string
	Query         url.Values
	Authorization string
	Body          string
	At            time.Time
}

// JetLovers is a fake JetLovers server. It holds the flights of the account of Nina,
// answers them in pages of 20 the oldest date first, and records each request.
type JetLovers struct {
	mu       sync.Mutex
	requests []JetLoversRequest
	items    []map[string]any

	// UserID is the JetLovers user id that the sign in answers.
	UserID int64
	// SignInStatus, when set, answers the sign in with the status.
	SignInStatus int
	// FlightsStatuses answers the next reads of the flights, one status each. A zero
	// item lets the read pass.
	FlightsStatuses []int
}

// NewJetLovers starts a fake JetLovers server of the account of Nina, and answers it
// with its address.
func NewJetLovers(t *testing.T) (*JetLovers, string) {
	t.Helper()

	fake := &JetLovers{UserID: NinaJetLoversID}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)

	return fake, server.URL
}

// Hold adds the flights to the account, as JetLovers gives them.
func (j *JetLovers) Hold(items ...map[string]any) {
	j.mu.Lock()
	defer j.mu.Unlock()

	j.items = append(j.items, items...)
	slices.SortStableFunc(j.items, func(a, b map[string]any) int {
		return strings.Compare(fmt.Sprint(a["dt"]), fmt.Sprint(b["dt"]))
	})
}

// Requests answers every request so far.
func (j *JetLovers) Requests() []JetLoversRequest {
	j.mu.Lock()
	defer j.mu.Unlock()

	return slices.Clone(j.requests)
}

// ServeHTTP answers the sign in, the sign out, and the pages of the flights.
func (j *JetLovers) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	body, _ := io.ReadAll(req.Body)

	j.mu.Lock()
	defer j.mu.Unlock()

	j.requests = append(j.requests, JetLoversRequest{
		Method:        req.Method,
		Path:          req.URL.Path,
		Query:         req.URL.Query(),
		Authorization: req.Header.Get("Authorization"),
		Body:          string(body),
		At:            time.Now(),
	})

	switch {
	case req.Method == http.MethodPost && req.URL.Path == "/login/email":
		j.signIn(w, body)
	case req.Method == http.MethodDelete && req.URL.Path == "/login":
		w.WriteHeader(http.StatusNoContent)
	case req.Method == http.MethodGet &&
		req.URL.Path == "/users/"+strconv.FormatInt(j.UserID, 10)+"/flights":
		j.flights(w, req)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (j *JetLovers) signIn(w http.ResponseWriter, body []byte) {
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	_ = json.Unmarshal(body, &credentials)

	switch {
	case j.SignInStatus != 0:
		w.WriteHeader(j.SignInStatus)
	case credentials.Password != JetLoversPassword:
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Invalid credentials"}`))
	default:
		writeJSON(w, map[string]any{
			"token": JetLoversToken,
			"user":  map[string]any{"id": j.UserID, "email": credentials.Email},
		})
	}
}

func (j *JetLovers) flights(w http.ResponseWriter, req *http.Request) {
	if len(j.FlightsStatuses) > 0 {
		status := j.FlightsStatuses[0]
		j.FlightsStatuses = j.FlightsStatuses[1:]

		if status != 0 {
			w.WriteHeader(status)

			return
		}
	}

	if req.Header.Get("Authorization") != JetLoversToken {
		w.WriteHeader(http.StatusForbidden)

		return
	}

	number, err := strconv.Atoi(req.URL.Query().Get("page"))
	if err != nil || number < 1 {
		number = 1
	}

	total := (len(j.items) + JetLoversPageSize - 1) / JetLoversPageSize
	start := min((number-1)*JetLoversPageSize, len(j.items))
	end := min(start+JetLoversPageSize, len(j.items))

	writeJSON(w, map[string]any{
		"data": j.items[start:end],
		"meta": map[string]any{"pagination": map[string]any{
			"total": len(j.items), "total_pages": total, "current_page": number,
		}},
	})
}

func writeJSON(w http.ResponseWriter, value map[string]any) {
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

// Item answers the flight as JetLovers gives it, with the codes of JetLovers.
func Item(flight model.JetLoversFlight) map[string]any {
	airport := func(found model.JetLoversAirport) map[string]any {
		return map[string]any{
			memberCode: found.Code,
			memberName: found.Name,
			"city":     deref(found.City),
			"country": map[string]any{
				memberCode: deref(found.CountryCode),
				memberName: deref(found.Country),
			},
			"geo": map[string]any{"lat": found.Latitude, "lon": found.Longitude},
		}
	}

	item := map[string]any{
		"id":           flight.JetLoversID,
		"dt":           flight.FlownOn.Format(time.DateOnly),
		"miles":        flight.DistanceMiles,
		"departure":    airport(flight.Departure),
		"arrival":      airport(flight.Arrival),
		"flightnum":    flight.FlightNumber,
		"aircraft_reg": flight.Registration,
		"seat":         flight.Seat,
		"class":        code(flight.Class, map[string]string{model.FlightClassEconomy: "E"}),
		"reason":       code(flight.Reason, map[string]string{model.FlightReasonLeisure: "L"}),
		"seat_type":    code(flight.SeatType, map[string]string{model.SeatTypeWindow: "W"}),
		"ts":           flight.FlownOn.Unix(),
	}

	if flight.EnteredAt != nil {
		item["created"] = flight.EnteredAt.Unix()
	}

	if flight.Airline != nil {
		item["airline"] = map[string]any{
			"id": flight.Airline.JetLoversID, memberName: flight.Airline.Name,
			"iata": deref(flight.Airline.IATA), "icao": deref(flight.Airline.ICAO),
			"country": deref(flight.Airline.Country), "active": "Y",
		}
	}

	if flight.Aircraft != nil {
		item["aircraft"] = map[string]any{
			memberCode: flight.Aircraft.Code,
			memberName: flight.Aircraft.Name,
		}
	}

	return item
}

// Flights answers count items of distinct flights from AMS to TBS, one a day from
// 2026-01-01.
func Flights(count int) []map[string]any {
	items := make([]map[string]any, count)

	for i := range items {
		flight := FlightC()
		flight.JetLoversID = int64(manyFlightsIDs + i)
		flight.FlownOn = time.Date(2026, time.January, 1+i, 0, 0, 0, 0, time.UTC)
		items[i] = Item(flight)
	}

	return items
}

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func code(word *string, codes map[string]string) any {
	if word == nil {
		return nil
	}

	return codes[*word]
}

// ConnectJetLovers connects the JetLovers account of the fake for the user at the
// moment of the clock.
func (p *Pulse) ConnectJetLovers(t *testing.T, user string) {
	t.Helper()

	_, err := p.JetLoversService.Connect(ActingAs(user), p.Logger(), NinaEmail, JetLoversPassword)
	require.NoError(t, err)
}
