package model

import (
	"encoding/json"
	"errors"
	"fmt"
)

var errCountsShape = errors.New("the counts are not JSON")

// SourceCounts maps a source to the count of its events on one day.
type SourceCounts map[string]int

// Scan reads the JSON object that the database aggregates.
func (c *SourceCounts) Scan(source any) error {
	raw, ok := source.([]byte)
	if !ok {
		return fmt.Errorf("scanning the counts of %T: %w", source, errCountsShape)
	}

	if err := json.Unmarshal(raw, c); err != nil {
		return fmt.Errorf("scanning the counts: %w", err)
	}

	return nil
}

// ActivityDay is the count of events of each source on one local day.
type ActivityDay struct {
	Day    string       `db:"day"`
	Counts SourceCounts `db:"counts"`
}
