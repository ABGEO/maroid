package model

import "time"

// APIKeyNameMaxLength is the most characters that the name of an API key holds.
const APIKeyNameMaxLength = 100

// APIKeyState says whether an API key still authenticates a request.
type APIKeyState string

const (
	// APIKeyStateActive is a key whose expiry has not passed.
	APIKeyStateActive APIKeyState = "active"
	// APIKeyStateExpired is a key whose expiry passed. It stays listed until its user
	// revokes it.
	APIKeyStateExpired APIKeyState = "expired"
)

// APIKey is one API key of a user, as its user reads it. It holds no value.
type APIKey struct {
	ID          string `db:"id"`
	UserID      string `db:"user_id"`
	WorkspaceID string `db:"workspace_id"`
	Name        string `db:"name"`
	LastFour    string `db:"last_four"`
	// ExpiresOn is the last date on which the key works, in the time zone of its user
	// at the creation. It is nil for a key with no expiry.
	ExpiresOn  *time.Time  `db:"expires_on"`
	ExpiresAt  *time.Time  `db:"expires_at"`
	LastUsedAt *time.Time  `db:"last_used_at"`
	State      APIKeyState `db:"state"`
	CreatedAt  time.Time   `db:"created_at"`
	UpdatedAt  time.Time   `db:"updated_at"`
}

// APIKeyInput is what a person names when they create an API key.
type APIKeyInput struct {
	Name        string
	WorkspaceID string
	// ExpiresOn is a date at midnight UTC, or nil for no expiry.
	ExpiresOn *time.Time
}

// APIKeyInsert is the row that the hub writes for a new API key.
type APIKeyInsert struct {
	APIKeyInput

	Digest    []byte
	LastFour  string
	ExpiresAt *time.Time
}

// APIKeyGrant is what an active API key gives a request: its user and its workspace.
type APIKeyGrant struct {
	ID          string     `db:"id"`
	UserID      string     `db:"user_id"`
	WorkspaceID string     `db:"workspace_id"`
	LastUsedAt  *time.Time `db:"last_used_at"`
}
