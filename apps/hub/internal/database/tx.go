package database

import (
	"context"
	"encoding/hex"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
)

type apiKeyDigestKey struct{}

// ContextWithAPIKeyDigest returns a context whose scope transaction sets
// app.api_key_digest, which the read policy of the API keys compares with a digest.
func ContextWithAPIKeyDigest(ctx context.Context, digest []byte) context.Context {
	return context.WithValue(ctx, apiKeyDigestKey{}, hex.EncodeToString(digest))
}

func apiKeyDigestFromContext(ctx context.Context) string {
	digest, _ := ctx.Value(apiKeyDigestKey{}).(string)

	return digest
}

// WithScopeTx runs fn inside a transaction that carries the acting user, the acting
// workspace, and the digest of an API key of the context. A value that the context
// does not carry is the empty string, and the policy of its scope then shows no row.
func WithScopeTx(ctx context.Context, db *sqlx.DB, fn func(*sqlx.Tx) error) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}

	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(
		ctx,
		`SELECT set_config('app.user_id', $1, true), set_config('app.workspace_id', $2, true),
			set_config('app.api_key_digest', $3, true)`,
		pluginapi.ActingUserFromContext(ctx),
		pluginapi.ActingWorkspaceFromContext(ctx),
		apiKeyDigestFromContext(ctx),
	)
	if err != nil {
		return fmt.Errorf("setting the scope: %w", err)
	}

	if err = fn(tx); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

// WithTx runs fn inside a transaction that carries no acting user.
func WithTx(ctx context.Context, db *sqlx.DB, fn func(*sqlx.Tx) error) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}

	defer func() { _ = tx.Rollback() }()

	if err = fn(tx); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

// FetchTx runs load inside a transaction that carries no acting user, and answers the
// value that load produced.
func FetchTx[T any](ctx context.Context, db *sqlx.DB, load func(*sqlx.Tx) (T, error)) (T, error) {
	var result T

	err := WithTx(ctx, db, func(tx *sqlx.Tx) error {
		var loadErr error

		result, loadErr = load(tx)

		return loadErr
	})

	return result, err
}

// FetchScopeTx runs load inside a transaction that carries the acting user and the
// acting workspace of the context, and answers the value that load produced.
func FetchScopeTx[T any](
	ctx context.Context,
	db *sqlx.DB,
	load func(*sqlx.Tx) (T, error),
) (T, error) {
	var result T

	err := WithScopeTx(ctx, db, func(tx *sqlx.Tx) error {
		var loadErr error

		result, loadErr = load(tx)

		return loadErr
	})

	return result, err
}
