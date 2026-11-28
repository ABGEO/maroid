package pulsetest

import (
	"bytes"
	"context"
	"sync"
	"time"

	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/service"
)

// Places is a fake service.PlaceSource. It answers Tbilisi unless Answer says
// otherwise, and records each call.
type Places struct {
	mu    sync.Mutex
	calls []model.Cell
	// Answer, when set, answers each call.
	Answer func(cell model.Cell) (model.Place, error)
}

var _ service.PlaceSource = (*Places)(nil)

// Reverse records the call and answers the place.
func (p *Places) Reverse(_ context.Context, cell model.Cell) (model.Place, error) {
	p.mu.Lock()
	p.calls = append(p.calls, cell)
	answer := p.Answer
	p.mu.Unlock()

	if answer != nil {
		return answer(cell)
	}

	return TbilisiPlace(cell), nil
}

// Calls answers the count of calls.
func (p *Places) Calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return len(p.calls)
}

// TbilisiPlace answers the city and the region of Tbilisi, in Georgia, at the cell.
func TbilisiPlace(cell model.Cell) model.Place {
	return model.Place{
		Cell:        cell,
		Found:       true,
		City:        new("Tbilisi"),
		Region:      new("Tbilisi"),
		Country:     new("Georgia"),
		CountryCode: new("GE"),
	}
}

// Weathers is a fake service.WeatherSource. It answers a day of rain unless Answer
// says otherwise, and records each call.
type Weathers struct {
	mu    sync.Mutex
	calls int
	// Answer, when set, answers each call.
	Answer func(cell model.Cell, date time.Time) (model.DayWeather, error)
}

var _ service.WeatherSource = (*Weathers)(nil)

// Day records the call and answers the day weather.
func (w *Weathers) Day(
	_ context.Context,
	cell model.Cell,
	_ string,
	date time.Time,
) (model.DayWeather, error) {
	w.mu.Lock()
	w.calls++
	answer := w.Answer
	w.mu.Unlock()

	if answer != nil {
		return answer(cell, date)
	}

	return Rain(cell, date), nil
}

// Calls answers the count of calls.
func (w *Weathers) Calls() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.calls
}

// The values of the day of rain of the scenarios.
const (
	rainMax           = 12.1
	rainMin           = 4.3
	rainMean          = 8.0
	rainPrecipitation = 3.2
	rainSunshine      = 5.0
	rainWind          = 14.4
)

// Rain answers a day of rain at the cell: 12.1 and 4.3 °C, 3.2 mm, 5 hours of sun.
func Rain(cell model.Cell, date time.Time) model.DayWeather {
	return model.DayWeather{
		Cell:            cell,
		LocalDate:       date,
		TemperatureMax:  rainMax,
		TemperatureMin:  rainMin,
		TemperatureMean: rainMean,
		PrecipitationMM: rainPrecipitation,
		SunshineHours:   rainSunshine,
		WindSpeedMaxKMH: rainWind,
		Condition:       model.ConditionRain,
	}
}

// Limiter is a fake limiter that never waits and counts each wait.
type Limiter struct {
	mu    sync.Mutex
	waits int
}

// Wait counts the wait.
func (l *Limiter) Wait(_ context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.waits++

	return nil
}

// Waits answers the count of waits.
func (l *Limiter) Waits() int {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.waits
}

// Logs keeps every log line that a test writes.
type Logs struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

// Write keeps the line.
func (l *Logs) Write(line []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.buffer.Write(line) //nolint:wrapcheck // a buffer in memory.
}

// String answers every line so far.
func (l *Logs) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.buffer.String()
}
