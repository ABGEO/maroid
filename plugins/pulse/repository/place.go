package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	paramCellLat   = "cell_lat"
	paramCellLng   = "cell_lng"
	paramLocalDate = "local_date"

	cellColumns = "CAST(cell_lat AS float8) AS cell_lat, CAST(cell_lng AS float8) AS cell_lng"
)

// PlaceRepository defines the data access contract for Place entities.
type PlaceRepository interface {
	GetByCell(ctx context.Context, cell model.Cell) (*model.Place, error)
	Insert(ctx context.Context, entity *model.Place) error
}

// Place reads and writes the places of the acting user. It never changes a place.
type Place struct {
	tx *sqlx.Tx
}

var _ PlaceRepository = (*Place)(nil)

// NewPlace creates a Place repository over the transaction.
func NewPlace(tx *sqlx.Tx) *Place {
	return &Place{tx: tx}
}

// GetByCell answers the place of the cell, or nil when pulse holds none.
func (r *Place) GetByCell(ctx context.Context, cell model.Cell) (*model.Place, error) {
	var entity model.Place

	err := getNamed(ctx, r.tx, &entity, `
		SELECT id, `+cellColumns+`, found, city, region, country, country_code,
		       created_at, updated_at
		FROM places WHERE cell_lat = :cell_lat AND cell_lng = :cell_lng;`,
		cellParams(cell))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // a cell with no place is no error.
	}

	if err != nil {
		return nil, fmt.Errorf("getting the Place of the cell: %w", err)
	}

	return &entity, nil
}

// Insert stores the place of its cell and refreshes the entity with the stored row.
// When another run stored the cell first, the entity takes that row.
func (r *Place) Insert(ctx context.Context, entity *model.Place) error {
	_, err := execNamed(ctx, r.tx, `
		INSERT INTO places (cell_lat, cell_lng, found, city, region, country, country_code)
		VALUES (:cell_lat, :cell_lng, :found, :city, :region, :country, :country_code)
		ON CONFLICT ON CONSTRAINT places_cell_key DO NOTHING;`,
		entity)
	if err != nil {
		return fmt.Errorf("inserting Place: %w", err)
	}

	stored, err := r.GetByCell(ctx, entity.Cell)
	if err != nil {
		return err
	}

	if stored == nil {
		return fmt.Errorf("inserting Place: %w", sql.ErrNoRows)
	}

	*entity = *stored

	return nil
}

// DayWeatherRepository defines the data access contract for DayWeather entities.
type DayWeatherRepository interface {
	GetByCellDay(ctx context.Context, cell model.Cell, date time.Time) (*model.DayWeather, error)
	Insert(ctx context.Context, entity *model.DayWeather) error
}

// DayWeather reads and writes the day weathers of the acting user. It never changes
// a day weather.
type DayWeather struct {
	tx *sqlx.Tx
}

var _ DayWeatherRepository = (*DayWeather)(nil)

// NewDayWeather creates a DayWeather repository over the transaction.
func NewDayWeather(tx *sqlx.Tx) *DayWeather {
	return &DayWeather{tx: tx}
}

// GetByCellDay answers the weather of the day in the cell, or nil when pulse holds
// none.
func (r *DayWeather) GetByCellDay(
	ctx context.Context,
	cell model.Cell,
	date time.Time,
) (*model.DayWeather, error) {
	var entity model.DayWeather

	params := cellParams(cell)
	params[paramLocalDate] = date.Format(time.DateOnly)

	err := getNamed(ctx, r.tx, &entity, `
		SELECT id, `+cellColumns+`, local_date,
		       CAST(temperature_max AS float8) AS temperature_max,
		       CAST(temperature_min AS float8) AS temperature_min,
		       CAST(temperature_mean AS float8) AS temperature_mean,
		       CAST(precipitation_mm AS float8) AS precipitation_mm,
		       CAST(snowfall_cm AS float8) AS snowfall_cm,
		       CAST(sunshine_hours AS float8) AS sunshine_hours,
		       CAST(wind_speed_max_kmh AS float8) AS wind_speed_max_kmh,
		       condition, created_at, updated_at
		FROM day_weathers
		WHERE cell_lat = :cell_lat AND cell_lng = :cell_lng
		  AND local_date = CAST(:local_date AS date);`,
		params)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // a day with no weather is no error.
	}

	if err != nil {
		return nil, fmt.Errorf("getting the DayWeather of the cell: %w", err)
	}

	return &entity, nil
}

// Insert stores the weather of its day and cell, and refreshes the entity with the
// stored row. When another run stored the day first, the entity takes that row.
func (r *DayWeather) Insert(ctx context.Context, entity *model.DayWeather) error {
	_, err := execNamed(ctx, r.tx, `
		INSERT INTO day_weathers (
			cell_lat, cell_lng, local_date, temperature_max, temperature_min,
			temperature_mean, precipitation_mm, snowfall_cm, sunshine_hours,
			wind_speed_max_kmh, condition
		)
		VALUES (
			:cell_lat, :cell_lng, CAST(:local_date AS date), :temperature_max, :temperature_min,
			:temperature_mean, :precipitation_mm, :snowfall_cm, :sunshine_hours,
			:wind_speed_max_kmh, :condition
		)
		ON CONFLICT ON CONSTRAINT day_weathers_cell_day_key DO NOTHING;`,
		map[string]any{
			paramCellLat:         entity.Latitude,
			paramCellLng:         entity.Longitude,
			paramLocalDate:       entity.LocalDate.Format(time.DateOnly),
			"temperature_max":    entity.TemperatureMax,
			"temperature_min":    entity.TemperatureMin,
			"temperature_mean":   entity.TemperatureMean,
			"precipitation_mm":   entity.PrecipitationMM,
			"snowfall_cm":        entity.SnowfallCM,
			"sunshine_hours":     entity.SunshineHours,
			"wind_speed_max_kmh": entity.WindSpeedMaxKMH,
			"condition":          entity.Condition,
		})
	if err != nil {
		return fmt.Errorf("inserting DayWeather: %w", err)
	}

	stored, err := r.GetByCellDay(ctx, entity.Cell, entity.LocalDate)
	if err != nil {
		return err
	}

	if stored == nil {
		return fmt.Errorf("inserting DayWeather: %w", sql.ErrNoRows)
	}

	*entity = *stored

	return nil
}

func cellParams(cell model.Cell) map[string]any {
	return map[string]any{paramCellLat: cell.Latitude, paramCellLng: cell.Longitude}
}
