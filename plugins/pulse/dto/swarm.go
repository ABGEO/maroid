package dto

import (
	"strings"
	"time"

	"github.com/abgeo/maroid/plugins/pulse/model"
)

// SwarmMeta is the status that Swarm puts in each answer of its API.
//
//nolint:tagliatelle // Swarm names its members in camelCase.
type SwarmMeta struct {
	Code      int    `json:"code"`
	ErrorType string `json:"errorType"`
}

// SwarmTokenAnswer is the answer of Swarm to the exchange of a code.
type SwarmTokenAnswer struct {
	AccessToken string `json:"access_token"`
}

// SwarmSelfAnswer is the answer of Swarm about the person who holds the token.
type SwarmSelfAnswer struct {
	Meta     SwarmMeta `json:"meta"`
	Response struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	} `json:"response"`
}

// SwarmCheckinsAnswer is one page of the Swarm check-ins of the person.
type SwarmCheckinsAnswer struct {
	Meta     SwarmMeta `json:"meta"`
	Response struct {
		Checkins struct {
			Items []SwarmCheckinDTO `json:"items"`
		} `json:"checkins"`
	} `json:"response"`
}

// SwarmCheckinDTO is one Swarm check-in as Swarm gives it. CreatedAt is a Unix
// second, and TimeZoneOffset is minutes.
//
//nolint:tagliatelle // Swarm names its members in camelCase.
type SwarmCheckinDTO struct {
	ID             string         `json:"id"`
	CreatedAt      int64          `json:"createdAt"`
	TimeZoneOffset int            `json:"timeZoneOffset"`
	Shout          *string        `json:"shout"`
	Venue          *SwarmVenueDTO `json:"venue"`
}

// SwarmVenueDTO is the venue of a Swarm check-in.
type SwarmVenueDTO struct {
	ID         string             `json:"id"`
	Name       string             `json:"name"`
	Location   SwarmLocationDTO   `json:"location"`
	Categories []SwarmCategoryDTO `json:"categories"`
}

// SwarmLocationDTO is the coordinate and the place of a venue.
type SwarmLocationDTO struct {
	Latitude    *float64 `json:"lat"`
	Longitude   *float64 `json:"lng"`
	City        string   `json:"city"`
	State       string   `json:"state"`
	Country     string   `json:"country"`
	CountryCode string   `json:"cc"`
}

// SwarmCategoryDTO is a category of a venue.
//
//nolint:tagliatelle // Swarm names its members in camelCase.
type SwarmCategoryDTO struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	PluralName   string `json:"pluralName"`
	ShortName    string `json:"shortName"`
	CategoryCode *int   `json:"categoryCode"`
	Primary      bool   `json:"primary"`
	Icon         *struct {
		Prefix string `json:"prefix"`
		Suffix string `json:"suffix"`
	} `json:"icon"`
}

// Model answers the Swarm check-in, and false for an item with no venue or a venue
// with no coordinate, which pulse skips.
//
// PULSE-FR-116, PULSE-FR-117: the moment, the offset, the shout, the venue with its
// primary category, and the place that Swarm names for the venue.
func (d SwarmCheckinDTO) Model() (model.SwarmCheckin, bool) {
	venue := d.Venue
	if venue == nil || venue.Location.Latitude == nil || venue.Location.Longitude == nil {
		return model.SwarmCheckin{}, false
	}

	return model.SwarmCheckin{
		SwarmID: d.ID,
		Venue: model.SwarmVenue{
			SwarmID:     venue.ID,
			Name:        venue.Name,
			Category:    primaryCategory(venue.Categories),
			Latitude:    *venue.Location.Latitude,
			Longitude:   *venue.Location.Longitude,
			City:        present(venue.Location.City),
			Region:      present(venue.Location.State),
			Country:     present(venue.Location.Country),
			CountryCode: present(strings.ToUpper(venue.Location.CountryCode)),
		},
		OccurredAt:    time.Unix(d.CreatedAt, 0).UTC(),
		OffsetMinutes: d.TimeZoneOffset,
		Shout:         presentPointer(d.Shout),
	}, true
}

func primaryCategory(categories []SwarmCategoryDTO) *model.SwarmCategory {
	for _, category := range categories {
		if !category.Primary {
			continue
		}

		converted := &model.SwarmCategory{
			SwarmID:    category.ID,
			Code:       category.CategoryCode,
			Name:       category.Name,
			PluralName: present(category.PluralName),
			ShortName:  present(category.ShortName),
		}

		if category.Icon != nil {
			converted.IconPrefix = present(category.Icon.Prefix)
			converted.IconSuffix = present(category.Icon.Suffix)
		}

		return converted
	}

	return nil
}

// present answers nil for a text with no character but space.
func present(text string) *string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

// presentPointer keeps the text as the person wrote it, and answers nil for a text
// with no character but space.
func presentPointer(text *string) *string {
	if text == nil || strings.TrimSpace(*text) == "" {
		return nil
	}

	return text
}
