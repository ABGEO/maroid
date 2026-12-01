package apikey

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"hash/crc32"
	"log/slog"
	"strings"
)

// Prefix starts every value, so a scanner finds a leaked key and the hub tells a key
// from a token of the identity provider.
const Prefix = "maroid_"

const (
	alphabet       = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	randomLength   = 43
	checksumLength = 6
	lastFourLength = 4
	valueLength    = len(Prefix) + randomLength + checksumLength
	redacted       = Prefix + "[redacted]"

	// unbiasedLimit is the largest multiple of the alphabet that a byte holds. A byte
	// at or above it would favor the first characters, so Generate draws again.
	unbiasedLimit = 248
)

// Value is the text of one API key and its digest. Its String and its LogValue hide
// the text, so a log record that names a Value holds no secret.
type Value struct {
	text   string
	digest [sha256.Size]byte
}

// Generate answers a new value: the prefix, 43 characters of base62 from a
// cryptographic source, and 6 characters of base62 that hold a checksum.
func Generate() (Value, error) {
	random := make([]byte, 0, randomLength)
	buffer := make([]byte, randomLength)

	for len(random) < randomLength {
		if _, err := rand.Read(buffer); err != nil {
			return Value{}, fmt.Errorf("reading random bytes: %w", err)
		}

		for _, drawn := range buffer {
			if drawn >= unbiasedLimit || len(random) == randomLength {
				continue
			}

			random = append(random, alphabet[int(drawn)%len(alphabet)])
		}
	}

	return newValue(Prefix + string(random) + checksum(string(random))), nil
}

// Parse answers the value of raw, and false for a text that cannot be a key: a wrong
// length, a wrong prefix, a character outside base62, or a wrong checksum. It reads
// no database.
func Parse(raw string) (Value, bool) {
	if len(raw) != valueLength || !strings.HasPrefix(raw, Prefix) {
		return Value{}, false
	}

	body := raw[len(Prefix):]
	for _, character := range body {
		if !strings.ContainsRune(alphabet, character) {
			return Value{}, false
		}
	}

	random := body[:randomLength]
	if checksum(random) != body[randomLength:] {
		return Value{}, false
	}

	return newValue(raw), true
}

func newValue(text string) Value {
	return Value{text: text, digest: sha256.Sum256([]byte(text))}
}

// checksum answers the CRC32 of random in base62, padded to six characters.
func checksum(random string) string {
	sum := crc32.ChecksumIEEE([]byte(random))
	encoded := make([]byte, checksumLength)

	for position := checksumLength - 1; position >= 0; position-- {
		encoded[position] = alphabet[sum%uint32(len(alphabet))]
		sum /= uint32(len(alphabet))
	}

	return string(encoded)
}

// Text answers the key itself. Only the answer that creates the key carries it.
func (v Value) Text() string {
	return v.text
}

// Digest answers the SHA-256 of the text, which the hub stores in place of the text.
func (v Value) Digest() []byte {
	return v.digest[:]
}

// LastFour answers the last four characters of the text. They come from the
// checksum, so they tell nothing about the random part.
func (v Value) LastFour() string {
	return v.text[len(v.text)-lastFourLength:]
}

// String answers the prefix and a mark in place of the text.
func (v Value) String() string {
	return redacted
}

// LogValue answers the same text as String.
func (v Value) LogValue() slog.Value {
	return slog.StringValue(redacted)
}
