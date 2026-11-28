// Package dto holds the shapes of the answers of the place and the weather sources.
package dto

import (
	"strings"

	"github.com/abgeo/maroid/plugins/pulse/model"
)

// Reverse is the answer of the place source for one coordinate.
type Reverse struct {
	Error   string   `json:"error"`
	Address *Address `json:"address"`
}

// Address holds the parts of an address that pulse reads. OpenStreetMap names a
// settlement by its size, so the city is one of several keys.
type Address struct {
	City         string `json:"city"`
	Town         string `json:"town"`
	Village      string `json:"village"`
	Hamlet       string `json:"hamlet"`
	Municipality string `json:"municipality"`
	State        string `json:"state"`
	Region       string `json:"region"`
	Province     string `json:"province"`
	County       string `json:"county"`
	Country      string `json:"country"`
	CountryCode  string `json:"country_code"`
}

// Found reports whether the answer names a place.
func (r Reverse) Found() bool {
	return r.Address != nil
}

// ToModel converts the address to the place of the cell.
func (r Reverse) ToModel(cell model.Cell) model.Place {
	address := r.Address
	if address == nil {
		return model.Place{Cell: cell}
	}

	return model.Place{
		Cell:  cell,
		Found: true,
		City: first(
			address.City, address.Town, address.Village, address.Hamlet, address.Municipality,
		),
		Region:      first(address.State, address.Region, address.Province, address.County),
		Country:     first(address.Country),
		CountryCode: first(strings.ToUpper(address.CountryCode)),
	}
}

func first(values ...string) *string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return &trimmed
		}
	}

	return nil
}
