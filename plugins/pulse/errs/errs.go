// Package errs defines the errors that the packages of pulse share.
package errs

import (
	"errors"
	"fmt"
)

// ErrPromptAnswered is returned when a value names a prompt that already holds one.
var ErrPromptAnswered = errors.New("value: the prompt already holds a value")

var (
	// ErrRoundClosed is returned for a press or a reply that another press, or a
	// tick, overtook.
	ErrRoundClosed = errors.New("round: the check-in is closed")
	// ErrChangeOpen is returned for a press on a round while another of its questions
	// changes.
	ErrChangeOpen = errors.New("round: a change of the check-in is open")
	// ErrPauseArgument is returned for an end of a pause that is no date and no
	// duration.
	ErrPauseArgument = errors.New("pause: the argument is no date and no duration")
	// ErrClockInvalid is returned for a local time outside 00:00 to 23:59.
	ErrClockInvalid = errors.New("clock: the value is no time from 00:00 to 23:59")
	// ErrListType is returned when a column holds no comma list.
	ErrListType = errors.New("list: the column holds no comma list")
)

var (
	// ErrQuestionHasValues is returned for a change of the type, or a delete, of a
	// question that holds a value.
	ErrQuestionHasValues = errors.New("question: the question holds a value")
	// ErrChoiceInUse is returned when a change leaves out a choice that a value
	// records.
	ErrChoiceInUse = errors.New("question: a value records the choice")
	// ErrChoiceUnknown is returned for a choice id that the question does not hold.
	ErrChoiceUnknown = errors.New("question: the question holds no such choice")
	// ErrQuestionUnusable is returned when a check-in names a question that is
	// archived or unknown.
	ErrQuestionUnusable = errors.New("checkin: the question is archived or unknown")
	// ErrQuestionLinked is returned when a check-in names a question that Apple Health
	// feeds, or a change gives such a question a new type.
	ErrQuestionLinked = errors.New("question: Apple Health feeds the question")

	// ErrMetricKeyTaken is returned when another metric of the person holds the key.
	ErrMetricKeyTaken = errors.New("health: another metric holds the key")

	// ErrMetricQuestionFed is returned when another metric of the person feeds the
	// question.
	ErrMetricQuestionFed = errors.New("health: another metric feeds the question")
)

// ChoiceUnknownError names the item of a list of choices whose id the question does
// not hold.
type ChoiceUnknownError struct {
	Index int
}

func (e *ChoiceUnknownError) Error() string {
	return fmt.Sprintf("%v: item %d", ErrChoiceUnknown, e.Index)
}

// Is matches ErrChoiceUnknown.
func (e *ChoiceUnknownError) Is(target error) bool {
	return target == ErrChoiceUnknown
}

// ChoiceInUseError names the choice that a change left out while a value records it.
type ChoiceInUseError struct {
	ID    string
	Label string
}

func (e *ChoiceInUseError) Error() string {
	return fmt.Sprintf("%v: %s", ErrChoiceInUse, e.ID)
}

// Is matches ErrChoiceInUse.
func (e *ChoiceInUseError) Is(target error) bool {
	return target == ErrChoiceInUse
}

// QuestionUnusableError names the item of the questions of a check-in that is
// archived or unknown.
type QuestionUnusableError struct {
	Index int
}

func (e *QuestionUnusableError) Error() string {
	return fmt.Sprintf("%v: item %d", ErrQuestionUnusable, e.Index)
}

// Is matches ErrQuestionUnusable.
func (e *QuestionUnusableError) Is(target error) bool {
	return target == ErrQuestionUnusable
}

// ErrPulseOff is returned for a pause or a resume while pulse is off for the person.
var ErrPulseOff = errors.New("settings: pulse is off")

var (
	// ErrPlaceSource is returned when the place source gives no answer that pulse reads.
	ErrPlaceSource = errors.New("place: the place source failed")
	// ErrWeatherSource is returned when the weather source gives no day weather that
	// pulse reads.
	ErrWeatherSource = errors.New("weather: the weather source failed")
	// ErrNoPlace is returned when the place source finds no place at the cell.
	ErrNoPlace = errors.New("place: the place source names no place")
)

var (
	// ErrSwarmSource is returned when Swarm gives no answer that pulse reads.
	ErrSwarmSource = errors.New("swarm: the Swarm source failed")
	// ErrSwarmRefused is returned when Swarm refuses the Swarm token of the person.
	ErrSwarmRefused = errors.New("swarm: Swarm refused the token")
	// ErrSwarmUnavailable is returned for a connect while the installation holds no
	// credentials of Maroid at Swarm.
	ErrSwarmUnavailable = errors.New("swarm: the installation holds no Swarm credentials")
	// ErrSwarmAccountDiffers is returned for a connect of a Swarm account that is not
	// the account of the first connection.
	ErrSwarmAccountDiffers = errors.New("swarm: the Swarm account differs from the first")
	// ErrNotConnected is returned for a backfill of a person with no Swarm connection.
	ErrNotConnected = errors.New("swarm: the person has no Swarm connection")
	// ErrReversedDays is returned for a backfill whose first day is after its last day.
	ErrReversedDays = errors.New("swarm: the first day is after the last day")
)

var (
	// ErrJetLoversSource is returned when JetLovers gives no answer that pulse reads.
	ErrJetLoversSource = errors.New("jetlovers: the JetLovers source failed")
	// ErrJetLoversRefused is returned when JetLovers refuses the email and the password,
	// or the JetLovers token of the person.
	ErrJetLoversRefused = errors.New("jetlovers: JetLovers refused the credentials")
	// ErrJetLoversAccountDiffers is returned for a connect of a JetLovers account that is
	// not the account of the first connection.
	ErrJetLoversAccountDiffers = errors.New(
		"jetlovers: the JetLovers account differs from the first",
	)
)

// QuestionLinkedError names the item of the questions of a check-in that Apple Health
// feeds.
type QuestionLinkedError struct {
	Index int
}

func (e *QuestionLinkedError) Error() string {
	return fmt.Sprintf("%v: item %d", ErrQuestionLinked, e.Index)
}

// Is matches ErrQuestionLinked.
func (e *QuestionLinkedError) Is(target error) bool {
	return target == ErrQuestionLinked
}
