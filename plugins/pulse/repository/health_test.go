package repository_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

const healthDay = "2026-11-30T00:00:00Z"

// stepsQuestion creates the number "Steps" of Nina and answers its identifier.
func stepsQuestion(t *testing.T, database pluginapi.PluginDB) string {
	t.Helper()

	return pulsetest.ID(t, database, nina, `
		INSERT INTO questions (type, prompt, config)
		VALUES ('number', 'Steps', '{"min": 0, "max": 100000}')
		RETURNING id::text`)
}

func insertHealthValue(t *testing.T, database pluginapi.PluginDB, questionID, source string) error {
	t.Helper()

	//nolint:wrapcheck // a fixture of a test.
	return database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		_, err := tx.Exec(`
			INSERT INTO question_values (question_id, type, occurred_at, answered_at, source, number_value)
			VALUES ($1, 'number', $2, now(), $3, 8421)`, questionID, healthDay, source)

		return err //nolint:wrapcheck // a fixture of a test.
	})
}

// PULSE-SC-183: a second Health value of one question at one date fails on the index,
// and a Telegram value at the same moment lands.
func TestOneHealthValueForOneDate(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)
	steps := stepsQuestion(t, database)

	require.NoError(t, insertHealthValue(t, database, steps, "apple_health"))

	err := insertHealthValue(t, database, steps, "apple_health")

	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "question_values_health_day_key", pgErr.ConstraintName)

	require.NoError(t, insertHealthValue(t, database, steps, "telegram"))
	assert.Equal(t, 2, count(t, database, nina, `SELECT count(*) FROM question_values`))
}

// insertMetric writes a metric of Nina through the repository, past the checks of the
// handler.
func insertMetric(
	t *testing.T,
	database pluginapi.PluginDB,
	key, questionID string,
) (string, error) {
	t.Helper()

	entity := model.HealthMetric{Key: key, QuestionID: questionID, LinkedAt: time.Now()}

	err := database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		return repository.NewHealthMetric(tx).Insert(t.Context(), &entity)
	})

	return entity.ID, err //nolint:wrapcheck // a fixture of a test.
}

// PULSE-SC-185: a write that loses the key or the question to another metric answers
// the sentinel of the refusal.
func TestARaceForAKeyOrAQuestion(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)
	steps := stepsQuestion(t, database)
	walk := pulsetest.ID(t, database, nina, `
		INSERT INTO questions (type, prompt, config)
		VALUES ('number', 'Walk', '{"min": 0, "max": 100}')
		RETURNING id::text`)

	_, err := insertMetric(t, database, "steps", steps)
	require.NoError(t, err)

	_, err = insertMetric(t, database, "steps", walk)
	require.ErrorIs(t, err, errs.ErrMetricKeyTaken)

	_, err = insertMetric(t, database, "walk", steps)
	require.ErrorIs(t, err, errs.ErrMetricQuestionFed)

	id, err := insertMetric(t, database, "walk", walk)
	require.NoError(t, err)

	err = database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		entity := model.HealthMetric{ID: id, Key: "steps", QuestionID: walk, LinkedAt: time.Now()}

		return repository.NewHealthMetric(tx).Update(t.Context(), &entity, nil)
	})
	require.ErrorIs(t, err, errs.ErrMetricKeyTaken)

	assert.Equal(t, 2, count(t, database, nina, `SELECT count(*) FROM health_metrics`))
}
