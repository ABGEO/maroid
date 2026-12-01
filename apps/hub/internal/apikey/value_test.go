package apikey_test

import (
	"crypto/sha256"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/apikey"
)

const (
	generatedValues = 100_000
	alphabet        = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	randomStart     = len("maroid_")
	randomLength    = 43
	overallSpread   = 0.02
	positionSpread  = 0.25
)

// APIKEY-SC-009: Each value carries the prefix, 256 random bits, and a checksum that
// refuses a changed character.
func TestGenerateAnswersValuesThatParse(t *testing.T) {
	t.Parallel()

	seen := make(map[string]struct{}, generatedValues)
	perPosition := make([][len(alphabet)]int, randomLength)

	var overall [len(alphabet)]int

	for range generatedValues {
		value, err := apikey.Generate()
		require.NoError(t, err)

		text := value.Text()
		require.Len(t, text, 56)
		require.True(t, strings.HasPrefix(text, "maroid_"))

		parsed, ok := apikey.Parse(text)
		require.True(t, ok)
		require.Equal(t, value.Digest(), parsed.Digest())

		_, repeated := seen[text]
		require.False(t, repeated)

		seen[text] = struct{}{}

		for position, character := range text[randomStart : randomStart+randomLength] {
			index := strings.IndexRune(alphabet, character)
			require.GreaterOrEqual(t, index, 0)

			perPosition[position][index]++
			overall[index]++
		}
	}

	expected := 1.0 / float64(len(alphabet))

	for index, count := range overall {
		frequency := float64(count) / float64(generatedValues*randomLength)
		assert.InDelta(
			t,
			expected,
			frequency,
			expected*overallSpread,
			"character %q",
			alphabet[index],
		)
	}

	for position, counts := range perPosition {
		for index, count := range counts {
			frequency := float64(count) / float64(generatedValues)
			assert.InDelta(t, expected, frequency, expected*positionSpread,
				"character %q at position %d", alphabet[index], position)
		}
	}
}

// APIKEY-SC-009: A value with one changed character fails the checksum.
func TestParseRefusesAChangedValue(t *testing.T) {
	t.Parallel()

	value, err := apikey.Generate()
	require.NoError(t, err)

	text := []byte(value.Text())

	replacement := byte('A')
	if text[randomStart] == replacement {
		replacement = 'B'
	}

	text[randomStart] = replacement

	_, ok := apikey.Parse(string(text))
	assert.False(t, ok)
}

// APIKEY-SC-009: Parse refuses a value of the wrong length, prefix, or alphabet.
func TestParseRefusesAMalformedValue(t *testing.T) {
	t.Parallel()

	value, err := apikey.Generate()
	require.NoError(t, err)

	text := value.Text()

	for name, raw := range map[string]string{
		"empty":                 "",
		"short":                 text[:55],
		"long":                  text + "0",
		"prefix":                "maroix_" + text[randomStart:],
		"alphabet":              text[:randomStart] + "-" + text[randomStart+1:],
		"identity provider jwt": "eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiIxIn0.c2lnbmF0dXJl",
	} {
		_, ok := apikey.Parse(raw)
		assert.False(t, ok, name)
	}
}

// APIKEY-SC-009: The digest is the SHA-256 of the whole value, and the last four
// characters end the value.
func TestValueCarriesItsDigestAndLastFour(t *testing.T) {
	t.Parallel()

	value, err := apikey.Generate()
	require.NoError(t, err)

	digest := sha256.Sum256([]byte(value.Text()))

	assert.Equal(t, digest[:], value.Digest())
	assert.Equal(t, value.Text()[len(value.Text())-4:], value.LastFour())
	assert.NotContains(t, value.String(), value.Text())
}
