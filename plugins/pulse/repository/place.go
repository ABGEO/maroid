package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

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

func cellParams(cell model.Cell) map[string]any {
	return map[string]any{paramCellLat: cell.Latitude, paramCellLng: cell.Longitude}
}
