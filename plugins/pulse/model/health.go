package model

import "time"

// HealthMetric is the row of one Apple Health metric that a person created: its key,
// its question, the moment the question was set, and the last receipt.
type HealthMetric struct {
	ID         string     `db:"id"`
	Key        string     `db:"key"`
	QuestionID string     `db:"question_id"`
	LinkedAt   time.Time  `db:"linked_at"`
	ReceivedAt *time.Time `db:"received_at"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
}

// HealthLink is a metric with the type, the prompt, the config, and the archive of
// its question.
type HealthLink struct {
	HealthMetric

	QuestionType       QuestionType `db:"question_type"`
	QuestionPrompt     string       `db:"question_prompt"`
	QuestionConfig     []byte       `db:"question_config"`
	QuestionArchivedAt *time.Time   `db:"question_archived_at"`
}

// Archived reports whether the question of the metric is archived.
func (l *HealthLink) Archived() bool {
	return l.QuestionArchivedAt != nil
}

// Number answers the config of the question of the metric.
func (l *HealthLink) Number() NumberConfig {
	question := Question{Config: l.QuestionConfig}

	return question.Number()
}

// HealthItem is one value of a push for one question and one date.
type HealthItem struct {
	QuestionID string
	Date       time.Time
	Value      float64
}

// HealthEvent is a Health value with the prompt and the config of its question, for
// the calendar.
type HealthEvent struct {
	ID         string    `db:"id"`
	QuestionID string    `db:"question_id"`
	OccurredAt time.Time `db:"occurred_at"`
	Number     float64   `db:"number_value"`
	Prompt     string    `db:"prompt"`
	Config     []byte    `db:"config"`
}

// Date answers the date of the value, which holds in every zone.
func (e *HealthEvent) Date() string {
	return e.OccurredAt.UTC().Format(time.DateOnly)
}

// Unit answers the unit of the question, or "" when it names none.
func (e *HealthEvent) Unit() string {
	question := Question{Config: e.Config}

	return question.Number().Unit
}
