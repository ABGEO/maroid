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

// Found reports whether the answer names a place: an address with a city, a region,
// or a country.
func (r Reverse) Found() bool {
	address := r.Address

	return address != nil &&
		(address.city() != nil || address.region() != nil || address.country() != nil)
}

// ToModel converts the address to the place of the cell.
func (r Reverse) ToModel(cell model.Cell) model.Place {
	address := r.Address
	if !r.Found() {
		return model.Place{Cell: cell}
	}

	return model.Place{
		Cell:        cell,
		Found:       true,
		City:        address.city(),
		Region:      address.region(),
		Country:     address.country(),
		CountryCode: first(strings.ToUpper(address.CountryCode)),
	}
}

func (a *Address) city() *string {
	return first(a.City, a.Town, a.Village, a.Hamlet, a.Municipality)
}

func (a *Address) region() *string {
	return first(a.State, a.Region, a.Province, a.County)
}

func (a *Address) country() *string {
	return first(a.Country)
}

func first(values ...string) *string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return &trimmed
		}
	}

	return nil
}
