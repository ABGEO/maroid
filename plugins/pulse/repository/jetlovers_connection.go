package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

const jetLoversConnectionColumns = `id, jetlovers_user_id, state, connected_at, synced_at,
	       failed_at, failure, created_at, updated_at`

// JetLoversConnectionRepository defines the data access contract for
// JetLoversConnection entities.
type JetLoversConnectionRepository interface {
	Get(ctx context.Context) (*model.JetLoversConnection, error)
	Connect(ctx context.Context, jetLoversUserID int64, now time.Time) error
	SetState(
		ctx context.Context,
		state model.ConnectionState,
		failure *string,
		now time.Time,
	) error
	Synced(ctx context.Context, now time.Time) error
	Failed(ctx context.Context, now time.Time, reason string) error
}

// JetLoversConnection reads and writes the JetLovers connection of the acting user.
type JetLoversConnection struct {
	tx *sqlx.Tx
}

var _ JetLoversConnectionRepository = (*JetLoversConnection)(nil)

// NewJetLoversConnection creates a JetLoversConnection repository over the transaction.
func NewJetLoversConnection(tx *sqlx.Tx) *JetLoversConnection {
	return &JetLoversConnection{tx: tx}
}

// Get answers the connection, or nil when the person never connected.
func (r *JetLoversConnection) Get(ctx context.Context) (*model.JetLoversConnection, error) {
	var entity model.JetLoversConnection

	err := getNamed(ctx, r.tx, &entity,
		"SELECT "+jetLoversConnectionColumns+" FROM jetlovers_connections;", map[string]any{})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // a person who never connected is no error.
	}

	if err != nil {
		return nil, fmt.Errorf("getting the JetLoversConnection: %w", err)
	}

	return &entity, nil
}

// Connect inserts the connection of the account with the first connection at the
// moment, or connects the row of the same account again. A row of another account
// changes nothing and answers errs.ErrJetLoversAccountDiffers.
func (r *JetLoversConnection) Connect(
	ctx context.Context,
	jetLoversUserID int64,
	now time.Time,
) error {
	affected, err := execNamed(ctx, r.tx, `
		INSERT INTO jetlovers_connections (jetlovers_user_id, state, connected_at)
		VALUES (:jetlovers_user_id, 'connected', :now)
		ON CONFLICT ON CONSTRAINT jetlovers_connections_user_key DO UPDATE
		SET state = 'connected', failed_at = NULL, failure = NULL
		WHERE jetlovers_connections.jetlovers_user_id = EXCLUDED.jetlovers_user_id;`,
		map[string]any{"jetlovers_user_id": jetLoversUserID, paramNow: now})
	if err != nil {
		return fmt.Errorf("connecting the JetLoversConnection: %w", err)
	}

	if affected == 0 {
		return errs.ErrJetLoversAccountDiffers
	}

	return nil
}

// SetState sets the state of the connection with the failure, which a nil clears.
func (r *JetLoversConnection) SetState(
	ctx context.Context,
	state model.ConnectionState,
	failure *string,
	now time.Time,
) error {
	_, err := execNamed(ctx, r.tx, `
		UPDATE jetlovers_connections
		SET state = :state,
		    failure = CAST(:failure AS text),
		    failed_at = CASE WHEN CAST(:failure AS text) IS NULL THEN NULL
		                     ELSE CAST(:now AS timestamptz) END;`,
		map[string]any{paramState: state, paramFailure: truncated(failure), paramNow: now})
	if err != nil {
		return fmt.Errorf("setting the state of the JetLoversConnection: %w", err)
	}

	return nil
}

// Synced records a sync that succeeded at the moment, and clears the failure.
func (r *JetLoversConnection) Synced(ctx context.Context, now time.Time) error {
	_, err := execNamed(ctx, r.tx, `
		UPDATE jetlovers_connections SET synced_at = :now, failed_at = NULL, failure = NULL;`,
		map[string]any{paramNow: now})
	if err != nil {
		return fmt.Errorf("recording the sync of the JetLoversConnection: %w", err)
	}

	return nil
}

// Failed records a sync that failed at the moment for the reason.
func (r *JetLoversConnection) Failed(ctx context.Context, now time.Time, reason string) error {
	_, err := execNamed(ctx, r.tx, `
		UPDATE jetlovers_connections SET failed_at = :now, failure = :failure;`,
		map[string]any{paramNow: now, paramFailure: truncated(&reason)})
	if err != nil {
		return fmt.Errorf("recording the failure of the JetLoversConnection: %w", err)
	}

	return nil
}
