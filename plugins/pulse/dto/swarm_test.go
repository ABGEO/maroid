package dto_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/dto"
)

// probeAnswer holds three items of the shape that the probe of 2026-11-29 read.
const probeAnswer = `{"meta":{"code":200},"response":{"checkins":{"count":3,"items":[
{"id":"6a0e","createdAt":1792786474,"type":"checkin","private":true,"timeZoneOffset":240,
 "shout":null,
 "venue":{"id":"palmebi","name":"Palmebi",
  "location":{"lat":41.717039,"lng":44.797151,"city":"Tbilisi","state":"City of Tbilisi",
              "country":"Georgia","cc":"ge"},
  "categories":[
   {"id":"other","name":"Bar","primary":false},
   {"id":"4d4b7105d754a06374d81259","name":"Restaurant","pluralName":"Restaurants",
    "shortName":"Restaurant","categoryCode":13065,"primary":true,
    "icon":{"prefix":"https://ss3.4sqi.net/img/categories_v2/food/default_","suffix":".png"}}]}},
{"id":"6a0f","createdAt":1792786000,"timeZoneOffset":240,"shout":"  ",
 "venue":{"id":"road","name":"Road","location":{"lat":42.1,"lng":43.2,"country":"Georgia","cc":"GE"},
  "categories":[]}},
{"id":"6a10","createdAt":1792785000,"timeZoneOffset":240,"shout":"Hello"}
]}}}`

// PULSE-SC-124: The conversion reads the moment, the offset, the venue, its primary
// category, and the place, and skips an item with no venue.
func TestTheConversionReadsTheProbeAnswer(t *testing.T) {
	t.Parallel()

	var answer dto.SwarmCheckinsAnswer

	require.NoError(t, json.Unmarshal([]byte(probeAnswer), &answer))
	require.Len(t, answer.Response.Checkins.Items, 3)

	first, kept := answer.Response.Checkins.Items[0].Model()
	require.True(t, kept)

	assert.Equal(t, "6a0e", first.SwarmID)
	assert.Equal(t, time.Date(2026, time.October, 23, 20, 14, 34, 0, time.UTC), first.OccurredAt)
	assert.Equal(t, 240, first.OffsetMinutes)
	assert.Nil(t, first.Shout)
	assert.Equal(t, "Palmebi", first.Venue.Name)
	assert.InDelta(t, 41.717039, first.Venue.Latitude, 1e-9)
	require.NotNil(t, first.Venue.Category)
	assert.Equal(t, "4d4b7105d754a06374d81259", first.Venue.Category.SwarmID)
	assert.Equal(t, "Restaurant", first.Venue.Category.Name)
	require.NotNil(t, first.Venue.Category.Code)
	assert.Equal(t, 13065, *first.Venue.Category.Code)
	assert.Equal(t, ".png", *first.Venue.Category.IconSuffix)
	assert.Equal(t, "Tbilisi", *first.Venue.City)
	assert.Equal(t, "City of Tbilisi", *first.Venue.Region)
	assert.Equal(t, "Georgia", *first.Venue.Country)
	assert.Equal(t, "GE", *first.Venue.CountryCode)

	second, kept := answer.Response.Checkins.Items[1].Model()
	require.True(t, kept)
	assert.Nil(t, second.Venue.City)
	assert.Nil(t, second.Venue.Category)
	assert.Nil(t, second.Shout)

	_, kept = answer.Response.Checkins.Items[2].Model()
	assert.False(t, kept)
}
