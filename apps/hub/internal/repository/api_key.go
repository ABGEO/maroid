package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/libs/rest/page"
)

const (
	keyColumns = `id, user_id, workspace_id, name, last_four, expires_on, expires_at,
		last_used_at, created_at, updated_at,
		CASE WHEN expires_at <= now() THEN 'expired' ELSE 'active' END AS state`
	keyMembershipConstraint = "api_keys_member_fkey"
)

// APIKeyRepository defines the data access contract for the API keys. The policy of
// the table answers the keys of the acting user, and a read by the digest answers the
// key whose digest the scope carries.
type APIKeyRepository interface {
	Create(ctx context.Context, insert model.APIKeyInsert) (*model.APIKey, error)
	List(ctx context.Context, seek page.Seek) ([]model.APIKey, error)
	Delete(ctx context.Context, id string) error
	GetByDigest(ctx context.Context, digest []byte) (*model.APIKeyGrant, error)
	Touch(ctx context.Context, id string) error
}

// APIKey is a SQL based implementation of APIKeyRepository.
type APIKey struct {
	tx *sqlx.Tx
}

var _ APIKeyRepository = (*APIKey)(nil)

// NewAPIKey creates a new APIKey repository instance.
func NewAPIKey(tx *sqlx.Tx) *APIKey {
	return &APIKey{tx: tx}
}

// Create writes a key of the acting user. A workspace that the acting user is no
// member of answers errs.ErrMemberNotFound.
func (r *APIKey) Create(ctx context.Context, insert model.APIKeyInsert) (*model.APIKey, error) {
	query := `
		INSERT INTO public.api_keys
			(workspace_id, name, digest, last_four, expires_on, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING ` + keyColumns + `;`

	var entity model.APIKey

	err := r.tx.GetContext(
		ctx,
		&entity,
		query,
		insert.WorkspaceID,
		insert.Name,
		insert.Digest,
		insert.LastFour,
		insert.ExpiresOn,
		insert.ExpiresAt,
	)
	if isForeignKeyViolation(err, keyMembershipConstraint) {
		return nil, fmt.Errorf("creating an APIKey: %w", errs.ErrMemberNotFound)
	}

	if err != nil {
		return nil, fmt.Errorf("creating an APIKey: %w", err)
	}

	return &entity, nil
}

// List answers the keys of the acting user beside the boundary, in the order of id.
func (r *APIKey) List(ctx context.Context, seek page.Seek) ([]model.APIKey, error) {
	operator, direction := ">", "ASC"
	if seek.Direction == page.DirectionBackward {
		operator, direction = "<", "DESC"
	}

	condition := "TRUE"
	arguments := []any{seek.Limit}

	if seek.Boundary != "" {
		condition = "id " + operator + " $2"

		arguments = append(arguments, seek.Boundary)
	}

	query := `SELECT ` + keyColumns + ` FROM public.api_keys
		WHERE ` + condition + `
		ORDER BY id ` + direction + `
		LIMIT $1;`

	var entities []model.APIKey

	if err := r.tx.SelectContext(ctx, &entities, query, arguments...); err != nil {
		return nil, fmt.Errorf("listing APIKey: %w", err)
	}

	if seek.Direction == page.DirectionBackward {
		slices.Reverse(entities)
	}

	return entities, nil
}

// Delete removes one key of the acting user. A key that the acting user does not hold
// answers errs.ErrAPIKeyNotFound.
func (r *APIKey) Delete(ctx context.Context, id string) error {
	result, err := r.tx.ExecContext(ctx, `DELETE FROM public.api_keys WHERE id = $1;`, id)
	if err != nil {
		return fmt.Errorf("deleting an APIKey: %w", err)
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("deleting an APIKey: %w", err)
	}

	if deleted == 0 {
		return fmt.Errorf("deleting an APIKey: %w", errs.ErrAPIKeyNotFound)
	}

	return nil
}

// GetByDigest answers the grant of the active key with the digest. An unknown key and
// an expired key both answer errs.ErrAPIKeyNotFound.
func (r *APIKey) GetByDigest(ctx context.Context, digest []byte) (*model.APIKeyGrant, error) {
	query := `SELECT id, user_id, workspace_id, last_used_at FROM public.api_keys
		WHERE digest = $1 AND (expires_at IS NULL OR expires_at > now());`

	var grant model.APIKeyGrant

	err := r.tx.GetContext(ctx, &grant, query, digest)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("getting an APIKey by digest: %w", errs.ErrAPIKeyNotFound)
	}

	if err != nil {
		return nil, fmt.Errorf("getting an APIKey by digest: %w", err)
	}

	return &grant, nil
}

// Touch records the last use of a key of the acting user, unless a use inside the
// last minute is already recorded. A request in parallel then writes nothing.
func (r *APIKey) Touch(ctx context.Context, id string) error {
	_, err := r.tx.ExecContext(ctx, `
		UPDATE public.api_keys SET last_used_at = now()
		WHERE id = $1
			AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute');`, id)
	if err != nil {
		return fmt.Errorf("touching an APIKey: %w", err)
	}

	return nil
}
