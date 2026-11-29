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

const (
	failureLength = 200

	connectionColumns = `id, swarm_user_id, state, connected_at, synced_at, failed_at, failure,
	       created_at, updated_at`
)

// SwarmConnectionRepository defines the data access contract for SwarmConnection
// entities.
type SwarmConnectionRepository interface {
	Get(ctx context.Context) (*model.SwarmConnection, error)
	Connect(ctx context.Context, swarmUserID string, now time.Time) error
	SetState(
		ctx context.Context,
		state model.ConnectionState,
		failure *string,
		now time.Time,
	) error
	Synced(ctx context.Context, now time.Time) error
	Failed(ctx context.Context, now time.Time, reason string) error
}

// SwarmConnection reads and writes the Swarm connection of the acting user.
type SwarmConnection struct {
	tx *sqlx.Tx
}

var _ SwarmConnectionRepository = (*SwarmConnection)(nil)

// NewSwarmConnection creates a SwarmConnection repository over the transaction.
func NewSwarmConnection(tx *sqlx.Tx) *SwarmConnection {
	return &SwarmConnection{tx: tx}
}

// Get answers the connection, or nil when the person never connected.
func (r *SwarmConnection) Get(ctx context.Context) (*model.SwarmConnection, error) {
	var entity model.SwarmConnection

	err := getNamed(ctx, r.tx, &entity,
		"SELECT "+connectionColumns+" FROM swarm_connections;", map[string]any{})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil //nolint:nilnil // a person who never connected is no error.
	}

	if err != nil {
		return nil, fmt.Errorf("getting the SwarmConnection: %w", err)
	}

	return &entity, nil
}

// Connect inserts the connection of the account with the first connection at the
// moment, or connects the row of the same account again.
//
// PULSE-FR-108: a row of another account changes nothing and answers
// errs.ErrSwarmAccountDiffers.
func (r *SwarmConnection) Connect(ctx context.Context, swarmUserID string, now time.Time) error {
	affected, err := execNamed(ctx, r.tx, `
		INSERT INTO swarm_connections (swarm_user_id, state, connected_at)
		VALUES (:swarm_user_id, 'connected', :now)
		ON CONFLICT ON CONSTRAINT swarm_connections_user_key DO UPDATE
		SET state = 'connected', failed_at = NULL, failure = NULL
		WHERE swarm_connections.swarm_user_id = EXCLUDED.swarm_user_id;`,
		map[string]any{"swarm_user_id": swarmUserID, paramNow: now})
	if err != nil {
		return fmt.Errorf("connecting the SwarmConnection: %w", err)
	}

	if affected == 0 {
		return errs.ErrSwarmAccountDiffers
	}

	return nil
}

// SetState sets the state of the connection with the failure, which a nil clears.
func (r *SwarmConnection) SetState(
	ctx context.Context,
	state model.ConnectionState,
	failure *string,
	now time.Time,
) error {
	_, err := execNamed(ctx, r.tx, `
		UPDATE swarm_connections
		SET state = :state,
		    failure = CAST(:failure AS text),
		    failed_at = CASE WHEN CAST(:failure AS text) IS NULL THEN NULL
		                     ELSE CAST(:now AS timestamptz) END;`,
		map[string]any{"state": state, "failure": truncated(failure), paramNow: now})
	if err != nil {
		return fmt.Errorf("setting the state of the SwarmConnection: %w", err)
	}

	return nil
}

// Synced records a sync that succeeded at the moment, and clears the failure.
func (r *SwarmConnection) Synced(ctx context.Context, now time.Time) error {
	_, err := execNamed(ctx, r.tx, `
		UPDATE swarm_connections SET synced_at = :now, failed_at = NULL, failure = NULL;`,
		map[string]any{paramNow: now})
	if err != nil {
		return fmt.Errorf("recording the sync of the SwarmConnection: %w", err)
	}

	return nil
}

// Failed records a sync that failed at the moment for the reason.
func (r *SwarmConnection) Failed(ctx context.Context, now time.Time, reason string) error {
	_, err := execNamed(ctx, r.tx, `
		UPDATE swarm_connections SET failed_at = :now, failure = :failure;`,
		map[string]any{paramNow: now, "failure": truncated(&reason)})
	if err != nil {
		return fmt.Errorf("recording the failure of the SwarmConnection: %w", err)
	}

	return nil
}

func truncated(failure *string) any {
	if failure == nil {
		return nil
	}

	runes := []rune(*failure)
	if len(runes) > failureLength {
		runes = runes[:failureLength]
	}

	return string(runes)
}
