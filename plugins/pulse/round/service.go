package round

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/message"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

// Plan is what one tick decided: the moment that fires, the check-ins that fire at
// it, and the mark of each check-in that skips an earlier occurrence.
type Plan struct {
	Moment time.Time
	Fire   []model.Checkin
	Skip   map[string]time.Time
}

// Closed is a round that expired, with the prompts that waited or changed in it.
type Closed struct {
	Round    model.Round
	Waiting  []Waiting
	Changing []Changing
}

// Waiting is a prompt that waited when its round closed, with its question.
type Waiting struct {
	Prompt   model.Prompt
	Question model.Question
}

// Changing is a prompt that changed when its round closed, with its question and the
// value that it keeps, or no value for a skip.
type Changing struct {
	Prompt   model.Prompt
	Question model.Question
	Value    *model.Value
}

// Service runs the rounds of the acting user.
type Service struct {
	logger    *slog.Logger
	db        pluginapi.PluginDB
	messenger message.Messenger
	now       func() time.Time
}

// NewService creates a Service. The clock answers the moment of each answer and
// each claim.
func NewService(
	logger *slog.Logger,
	db pluginapi.PluginDB,
	messenger message.Messenger,
	now func() time.Time,
) *Service {
	return &Service{logger: logger, db: db, messenger: messenger, now: now}
}

// CloseOpen marks the open rounds expired, with their prompts, inside the
// transaction. A moment keeps the rounds at or after it open. Expire runs after the
// commit with the result.
func CloseOpen(ctx context.Context, tx *sqlx.Tx, before *time.Time) ([]Closed, error) {
	rounds, err := repository.NewRound(tx).ExpireOpen(ctx, before)
	if err != nil {
		return nil, fmt.Errorf("expiring the open rounds: %w", err)
	}

	if len(rounds) == 0 {
		return nil, nil
	}

	ids := make([]string, 0, len(rounds))
	for _, round := range rounds {
		ids = append(ids, round.ID)
	}

	waited, err := repository.NewPrompt(tx).ExpireOf(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("expiring the prompts of the rounds: %w", err)
	}

	settled, values, err := settleChanging(ctx, tx, ids)
	if err != nil {
		return nil, err
	}

	questions, err := questionsByID(ctx, tx, promptQuestions(slices.Concat(waited, settled)))
	if err != nil {
		return nil, err
	}

	return group(rounds, waited, settled, questions, values), nil
}

// group puts each prompt that waited or changed under its round.
func group(
	rounds []model.Round,
	waited []model.Prompt,
	settled []model.Prompt,
	questions map[string]model.Question,
	values map[string]*model.Value,
) []Closed {
	closed := make([]Closed, 0, len(rounds))

	for _, round := range rounds {
		item := Closed{Round: round}

		for _, prompt := range waited {
			if prompt.RoundID == round.ID {
				item.Waiting = append(
					item.Waiting,
					Waiting{Prompt: prompt, Question: questions[prompt.QuestionID]},
				)
			}
		}

		for _, prompt := range settled {
			if prompt.RoundID == round.ID {
				item.Changing = append(item.Changing, Changing{
					Prompt:   prompt,
					Question: questions[prompt.QuestionID],
					Value:    values[prompt.ID],
				})
			}
		}

		closed = append(closed, item)
	}

	return closed
}

// Fire runs the plan: it expires each earlier open round, stores a round for each
// check-in that fires, moves every mark, and then sends the messages.
func (s *Service) Fire(ctx context.Context, plan Plan) error {
	var (
		closed []Closed
		fired  []model.Round
	)

	err := s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		var txErr error

		// A round that fires expires every earlier open round.
		if closed, txErr = CloseOpen(ctx, tx, &plan.Moment); txErr != nil {
			return txErr
		}

		if fired, txErr = insertRounds(ctx, tx, plan); txErr != nil {
			return txErr
		}

		return moveMarks(ctx, tx, plan)
	})
	if err != nil {
		return fmt.Errorf("firing the check-ins: %w", err)
	}

	s.Expire(ctx, closed)

	var sendErrs []error

	for _, round := range fired {
		if sendErr := s.offer(ctx, round); sendErr != nil {
			sendErrs = append(sendErrs, sendErr)
		}
	}

	return errors.Join(sendErrs...)
}

// Expire edits the messages of the rounds that closed, and releases their claims. A
// failure is logged with the round, and the expiry goes on.
func (s *Service) Expire(ctx context.Context, closed []Closed) {
	for _, item := range closed {
		if item.Round.StartMessageID != nil {
			s.edit(ctx, item.Round.ID, *item.Round.StartMessageID,
				ClosedText(item.Round.CheckinName, model.RoundStateExpired))
		}

		for _, waiting := range item.Waiting {
			if waiting.Prompt.MessageID == nil {
				continue
			}

			messageID := *waiting.Prompt.MessageID
			s.edit(ctx, item.Round.ID, messageID, ClosedQuestionText(
				&waiting.Question, PlaceOf(&waiting.Prompt), "expired"))
			s.closeClaim(ctx, item.Round.ID, &waiting.Question, messageID,
				AfterLocation(LocationExpired, ""))
		}

		for _, changing := range item.Changing {
			s.expireChange(ctx, item, changing)
		}
	}
}

// Press handles a press on a start prompt or on a question, and answers the notice
// that the client of the person shows.
func (s *Service) Press(ctx context.Context, press message.Press) (string, error) {
	err := s.press(ctx, press)

	switch {
	case errors.Is(err, errs.ErrRoundClosed):
		return ClosedNotice, nil
	case errors.Is(err, errs.ErrChangeOpen):
		return ChangeOpenNotice, nil
	case err != nil:
		return "", err
	}

	return "", nil
}

// Reply handles a typed reply or a shared location on a claimed question.
func (s *Service) Reply(ctx context.Context, reply message.Reply) error {
	var (
		prompt *model.Prompt
		asked  *model.Question
	)

	err := s.inTx(ctx, "finding the replied question", func(tx *sqlx.Tx) error {
		var findErr error

		if prompt, findErr = repository.NewPrompt(tx).
			GetByMessage(ctx, string(reply.Message)); findErr != nil {
			return fmt.Errorf("finding the prompt of the message: %w", findErr)
		}

		if prompt, findErr = changingInstead(ctx, tx, prompt); findErr != nil {
			return findErr
		}

		asked, findErr = loadQuestion(ctx, tx, prompt.QuestionID)

		return findErr
	})

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return s.release(ctx, reply.Message)
	case err != nil:
		return err
	case prompt.State == model.PromptStateChanging:
		return s.replyChange(ctx, prompt, asked, reply)
	case prompt.State != model.PromptStateWaiting:
		return s.release(ctx, reply.Message)
	}

	return s.replyWaiting(ctx, prompt, asked, reply)
}

// replyWaiting hands a reply to the waiting prompt that claimed it.
func (s *Service) replyWaiting(
	ctx context.Context,
	prompt *model.Prompt,
	asked *model.Question,
	reply message.Reply,
) error {
	answer, retry := ParseReply(asked, reply)
	if retry != "" {
		if _, sendErr := s.messenger.Send(ctx, message.Message{Text: retry}); sendErr != nil {
			return fmt.Errorf("sending the retry of the prompt %s: %w", prompt.ID, sendErr)
		}

		return nil
	}

	err := s.step(ctx, prompt, asked, answer)

	switch {
	case errors.Is(err, errs.ErrRoundClosed):
		return s.release(ctx, reply.Message)
	case errors.Is(err, errs.ErrChangeOpen):
		return s.retryChange(ctx, prompt)
	}

	return err
}

// expireChange shows the old answer of a prompt that changed when its round closed,
// with no button, and releases its claim. A location question that waited already
// removed the keyboard.
func (s *Service) expireChange(ctx context.Context, item Closed, changing Changing) {
	messageID := *changing.Prompt.MessageID
	s.edit(ctx, item.Round.ID, messageID, ClosedQuestionText(
		&changing.Question,
		PlaceOf(&changing.Prompt),
		ShownValue(&changing.Question, changing.Value),
	))

	if changing.Question.Type == model.QuestionTypeLocation && waitedForLocation(item.Waiting) {
		s.releaseClaim(ctx, item.Round.ID, messageID)

		return
	}

	s.closeClaim(ctx, item.Round.ID, &changing.Question, messageID,
		AfterLocation(LocationExpired, ""))
}

func waitedForLocation(waited []Waiting) bool {
	return slices.ContainsFunc(waited, func(waiting Waiting) bool {
		return waiting.Question.Type == model.QuestionTypeLocation
	})
}

// offer sends the start prompt of a stored round. A person whom Telegram does not
// reach gets the round expired, and the tick goes on.
func (s *Service) offer(ctx context.Context, round model.Round) error {
	id, err := s.messenger.Send(ctx, message.Message{
		Text: StartText(round.CheckinName, round.QuestionCount),
		Buttons: [][]message.Button{{
			{Label: "Start", Value: ValueStart},
			{Label: "Decline", Value: ValueDecline},
		}},
	})

	switch {
	case errors.Is(err, message.ErrUnreachable), errors.Is(err, message.ErrNoAccount):
		s.logger.WarnContext(ctx, "the person cannot receive the start prompt",
			slog.String("user", pluginapi.ActingUserFromContext(ctx)),
			slog.String("round", round.ID))

		return s.inTx(ctx, "expiring the unreachable round", func(tx *sqlx.Tx) error {
			_, moveErr := repository.NewRound(tx).
				Move(ctx, round.ID, model.RoundStateOffered, model.RoundStateExpired)
			if moveErr != nil {
				return fmt.Errorf("expiring the round %s: %w", round.ID, moveErr)
			}

			return nil
		})
	case err != nil:
		return fmt.Errorf("sending the start prompt of the round %s: %w", round.ID, err)
	}

	return s.inTx(ctx, "storing the start prompt", func(tx *sqlx.Tx) error {
		return repository.NewRound(tx).SetStartMessage(ctx, round.ID, string(id))
	})
}

func (s *Service) press(ctx context.Context, press message.Press) error {
	messageID := string(press.Message)

	var (
		round  *model.Round
		prompt *model.Prompt
		asked  *model.Question
	)

	err := s.inTx(ctx, "finding the pressed message", func(tx *sqlx.Tx) error {
		var findErr error

		round, findErr = repository.NewRound(tx).GetByStartMessage(ctx, messageID)

		switch {
		case findErr == nil:
			return nil
		case !errors.Is(findErr, sql.ErrNoRows):
			return fmt.Errorf("finding the round of the message: %w", findErr)
		}

		round = nil

		prompt, findErr = repository.NewPrompt(tx).GetByMessage(ctx, messageID)
		if findErr != nil {
			return fmt.Errorf("finding the prompt of the message: %w", findErr)
		}

		asked, findErr = loadQuestion(ctx, tx, prompt.QuestionID)

		return findErr
	})

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return errs.ErrRoundClosed
	case err != nil:
		return err
	case round != nil:
		return s.pressStart(ctx, round, press.Value)
	}

	return s.pressQuestion(ctx, prompt, asked, press.Value)
}

func (s *Service) pressQuestion(
	ctx context.Context,
	prompt *model.Prompt,
	asked *model.Question,
	value string,
) error {
	switch value {
	case ValueChange:
		return s.change(ctx, prompt, asked)
	case ValueKeep:
		return s.keep(ctx, prompt, asked)
	}

	answer, ok := ParsePress(asked, value)

	switch {
	case !ok:
		return errs.ErrRoundClosed
	case prompt.State == model.PromptStateChanging:
		return s.settle(ctx, prompt, asked, answer)
	}

	return s.step(ctx, prompt, asked, answer)
}

func (s *Service) pressStart(ctx context.Context, round *model.Round, value string) error {
	switch value {
	case ValueStart:
		return s.start(ctx, round)
	case ValueDecline:
		return s.decline(ctx, round)
	default:
		return errs.ErrRoundClosed
	}
}

// start moves an offered round to started and sends its first question.
func (s *Service) start(ctx context.Context, round *model.Round) error {
	var (
		first *model.Prompt
		asked *model.Question
	)

	err := s.inTx(ctx, "starting the round", func(tx *sqlx.Tx) error {
		started, moveErr := repository.NewRound(tx).
			Move(ctx, round.ID, model.RoundStateOffered, model.RoundStateStarted)
		if moveErr != nil {
			return fmt.Errorf("starting the round %s: %w", round.ID, moveErr)
		}

		*round = *started

		if first, moveErr = repository.NewPrompt(tx).WaitNext(ctx, round.ID); moveErr != nil {
			return fmt.Errorf("finding the first prompt of the round %s: %w", round.ID, moveErr)
		}

		asked, moveErr = loadQuestion(ctx, tx, first.QuestionID)

		return moveErr
	})
	if errors.Is(err, sql.ErrNoRows) {
		return errs.ErrRoundClosed
	}

	if err != nil {
		return err
	}

	s.edit(
		ctx,
		round.ID,
		*round.StartMessageID,
		StartedText(round.CheckinName, round.QuestionCount),
	)

	return s.ask(ctx, first, asked)
}

func (s *Service) decline(ctx context.Context, round *model.Round) error {
	err := s.inTx(ctx, "declining the round", func(tx *sqlx.Tx) error {
		_, moveErr := repository.NewRound(tx).
			Move(ctx, round.ID, model.RoundStateOffered, model.RoundStateDeclined)
		if moveErr != nil {
			return fmt.Errorf("declining the round %s: %w", round.ID, moveErr)
		}

		return nil
	})
	if errors.Is(err, sql.ErrNoRows) {
		return errs.ErrRoundClosed
	}

	if err != nil {
		return err
	}

	s.edit(
		ctx,
		round.ID,
		*round.StartMessageID,
		ClosedText(round.CheckinName, model.RoundStateDeclined),
	)

	return nil
}

// step closes the waiting prompt with the answer, records its value, and moves the
// round to its next question or to done, in one transaction. The messages follow
// the commit.
func (s *Service) step(
	ctx context.Context,
	prompt *model.Prompt,
	asked *model.Question,
	answer Answer,
) error {
	var done recorded

	err := s.inTx(ctx, "recording the answer", func(tx *sqlx.Tx) error {
		var txErr error

		done, txErr = s.record(ctx, tx, prompt, answer)

		return txErr
	})

	switch {
	case errors.Is(err, sql.ErrNoRows), errors.Is(err, errs.ErrPromptAnswered):
		return errs.ErrRoundClosed
	case err != nil:
		return err
	}

	round := done.round
	messageID := *prompt.MessageID
	s.editMarkup(
		ctx,
		round.ID,
		messageID,
		ClosedQuestionText(asked, PlaceOf(prompt), answer.Shown),
		ChangeMarkup(),
	)
	s.closeClaim(ctx, round.ID, asked, messageID, AfterLocation(afterText(answer.Skip), ""))

	if done.next != nil {
		return s.ask(ctx, done.next, done.nextAsks)
	}

	s.edit(
		ctx,
		round.ID,
		*round.StartMessageID,
		ClosedText(round.CheckinName, model.RoundStateDone),
	)

	closing := message.Message{Text: ClosingText(round.CheckinName, done.answered, done.skipped)}
	if _, err = s.messenger.Send(ctx, closing); err != nil {
		return fmt.Errorf("sending the closing message of the round %s: %w", round.ID, err)
	}

	return nil
}

// recorded is the outcome of record: the round, and its next prompt with its
// question, or the counts of a round that is done.
type recorded struct {
	round    *model.Round
	next     *model.Prompt
	nextAsks *model.Question
	answered int
	skipped  int
}

// record is the transaction of step.
func (s *Service) record(
	ctx context.Context,
	tx *sqlx.Tx,
	prompt *model.Prompt,
	answer Answer,
) (recorded, error) {
	prompts := repository.NewPrompt(tx)

	if err := repository.NewRound(tx).Lock(ctx, prompt.RoundID); err != nil {
		return recorded{}, fmt.Errorf("locking the round %s: %w", prompt.RoundID, err)
	}

	// The update on the expected state lets one press win.
	closed, err := prompts.Close(ctx, prompt.ID, settledState(answer.Skip))
	if errors.Is(err, sql.ErrNoRows) {
		return recorded{}, refusal(ctx, tx, prompt.RoundID)
	}

	if err != nil {
		return recorded{}, fmt.Errorf("closing the prompt %s: %w", prompt.ID, err)
	}

	round, err := repository.NewRound(tx).GetByID(ctx, closed.RoundID)
	if err != nil {
		return recorded{}, fmt.Errorf("reading the round %s: %w", closed.RoundID, err)
	}

	if !answer.Skip {
		if err = s.insertValue(ctx, tx, closed, round, answer); err != nil {
			return recorded{}, err
		}
	}

	next, err := prompts.WaitNext(ctx, round.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return endRound(ctx, tx, round.ID)
	}

	if err != nil {
		return recorded{}, fmt.Errorf("finding the next prompt of the round %s: %w", round.ID, err)
	}

	asks, err := loadQuestion(ctx, tx, next.QuestionID)

	return recorded{round: round, next: next, nextAsks: asks}, err
}

// endRound moves a round with no question left to done, also when every question
// was skipped, and counts its answers and its skips.
func endRound(ctx context.Context, tx *sqlx.Tx, roundID string) (recorded, error) {
	done, err := repository.NewRound(tx).
		Move(ctx, roundID, model.RoundStateStarted, model.RoundStateDone)
	if err != nil {
		return recorded{}, fmt.Errorf("ending the round %s: %w", roundID, err)
	}

	answered, skipped, err := repository.NewPrompt(tx).CountOf(ctx, roundID)
	if err != nil {
		return recorded{}, fmt.Errorf("counting the answers of the round %s: %w", roundID, err)
	}

	return recorded{round: done, answered: answered, skipped: skipped}, nil
}

// refusal answers why a waiting prompt took no answer: a change of the round is
// open, or the round is closed.
func refusal(ctx context.Context, tx *sqlx.Tx, roundID string) error {
	_, err := repository.NewPrompt(tx).Changing(ctx, roundID)

	switch {
	case err == nil:
		return errs.ErrChangeOpen
	case errors.Is(err, sql.ErrNoRows):
		return errs.ErrRoundClosed
	default:
		return fmt.Errorf("finding the changing prompt of the round %s: %w", roundID, err)
	}
}

// change reopens a question that holds an answer or a skip. A question with buttons
// reopens in place, and a number, a text, or a location is asked again below.
func (s *Service) change(ctx context.Context, prompt *model.Prompt, asked *model.Question) error {
	err := s.inTx(ctx, "reopening the question", func(tx *sqlx.Tx) error {
		if lockErr := repository.NewRound(tx).Lock(ctx, prompt.RoundID); lockErr != nil {
			return fmt.Errorf("locking the round %s: %w", prompt.RoundID, lockErr)
		}

		if _, reopenErr := repository.NewPrompt(tx).Reopen(ctx, prompt.ID); reopenErr != nil {
			return fmt.Errorf("reopening the prompt %s: %w", prompt.ID, reopenErr)
		}

		return nil
	})
	if errors.Is(err, sql.ErrNoRows) {
		return errs.ErrRoundClosed
	}

	if err != nil {
		return err
	}

	messageID := *prompt.MessageID

	if !asked.Type.ClaimsReply() {
		s.editMarkup(ctx, prompt.RoundID, messageID,
			PlaceOf(prompt).Numbered(AskText(asked)), ReopenMarkup(asked))

		return nil
	}

	s.edit(ctx, prompt.RoundID, messageID, AskedAgainText(asked, PlaceOf(prompt)))

	return s.send(ctx, prompt, ReopenMessage(asked, PlaceOf(prompt), s.now()))
}

// settle replaces the value of a changing prompt with the answer, or removes it for
// a skip. The waiting prompt stays as it is.
func (s *Service) settle(
	ctx context.Context,
	prompt *model.Prompt,
	asked *model.Question,
	answer Answer,
) error {
	var waiting model.QuestionType

	err := s.inTx(ctx, "changing the answer", func(tx *sqlx.Tx) error {
		settled, txErr := repository.NewPrompt(tx).
			Settle(ctx, prompt.ID, settledState(answer.Skip))
		if txErr != nil {
			return fmt.Errorf("settling the prompt %s: %w", prompt.ID, txErr)
		}

		round, txErr := repository.NewRound(tx).GetByID(ctx, settled.RoundID)
		if txErr != nil {
			return fmt.Errorf("reading the round %s: %w", settled.RoundID, txErr)
		}

		if txErr = repository.NewValue(tx).DeleteOfPrompt(ctx, prompt.ID); txErr != nil {
			return fmt.Errorf("removing the old value of the prompt %s: %w", prompt.ID, txErr)
		}

		if !answer.Skip {
			if txErr = s.insertValue(ctx, tx, settled, round, answer); txErr != nil {
				return txErr
			}
		}

		waiting, txErr = waitingType(ctx, tx, round.ID)

		return txErr
	})
	if errors.Is(err, sql.ErrNoRows) {
		return errs.ErrRoundClosed
	}

	if err != nil {
		return err
	}

	s.finishChange(ctx, prompt, asked, answer.Shown, afterText(answer.Skip), waiting)

	return nil
}

// keep settles a changing prompt back to its old answer, or to its skip.
func (s *Service) keep(ctx context.Context, prompt *model.Prompt, asked *model.Question) error {
	var (
		kept    *model.Value
		waiting model.QuestionType
	)

	err := s.inTx(ctx, "keeping the answer", func(tx *sqlx.Tx) error {
		values, txErr := repository.NewValue(tx).ListOfPrompts(ctx, []string{prompt.ID})
		if txErr != nil {
			return fmt.Errorf("reading the value of the prompt %s: %w", prompt.ID, txErr)
		}

		if len(values) > 0 {
			kept = &values[0]
		}

		_, txErr = repository.NewPrompt(tx).Settle(ctx, prompt.ID, settledState(kept == nil))
		if txErr != nil {
			return fmt.Errorf("settling the prompt %s: %w", prompt.ID, txErr)
		}

		waiting, txErr = waitingType(ctx, tx, prompt.RoundID)

		return txErr
	})
	if errors.Is(err, sql.ErrNoRows) {
		return errs.ErrRoundClosed
	}

	if err != nil {
		return err
	}

	s.finishChange(ctx, prompt, asked, ShownValue(asked, kept), afterText(kept == nil), waiting)

	return nil
}

// finishChange shows the answer of a settled prompt with Change, and releases its
// claim.
func (s *Service) finishChange(
	ctx context.Context,
	prompt *model.Prompt,
	asked *model.Question,
	shown string,
	after string,
	waiting model.QuestionType,
) {
	messageID := *prompt.MessageID
	s.editMarkup(
		ctx,
		prompt.RoundID,
		messageID,
		ClosedQuestionText(asked, PlaceOf(prompt), shown),
		ChangeMarkup(),
	)
	s.closeClaim(ctx, prompt.RoundID, asked, messageID, AfterLocation(after, waiting))
}

// replyChange hands a reply to the changing prompt of its round. A reply that the
// changing prompt cannot take gets a retry, and the claim stays.
func (s *Service) replyChange(
	ctx context.Context,
	prompt *model.Prompt,
	asked *model.Question,
	reply message.Reply,
) error {
	var err error

	answer, retry := ParseReply(asked, reply)

	switch {
	case asked.Type == model.QuestionTypeLocation && strings.TrimSpace(reply.Text) == keepLabel:
		err = s.keep(ctx, prompt, asked)
	case retry != "" || !asked.Type.ClaimsReply():
		return s.retryChange(ctx, prompt)
	default:
		err = s.settle(ctx, prompt, asked, answer)
	}

	if errors.Is(err, errs.ErrRoundClosed) {
		return s.release(ctx, reply.Message)
	}

	return err
}

// retryChange asks for the answer of the open change, and the claim stays.
func (s *Service) retryChange(ctx context.Context, prompt *model.Prompt) error {
	if _, err := s.messenger.Send(ctx, message.Message{Text: RetryChange}); err != nil {
		return fmt.Errorf(
			"sending the retry of the change of the round %s: %w",
			prompt.RoundID,
			err,
		)
	}

	return nil
}

func (s *Service) insertValue(
	ctx context.Context,
	tx *sqlx.Tx,
	prompt *model.Prompt,
	round *model.Round,
	answer Answer,
) error {
	asked, err := loadQuestion(ctx, tx, prompt.QuestionID)
	if err != nil {
		return err
	}

	// A value carries the moment of its occurrence, of its answer, and
	// its source.
	err = repository.NewValue(tx).Insert(ctx, &model.Value{
		QuestionID: prompt.QuestionID,
		Type:       asked.Type,
		OccurredAt: round.OccurrenceAt,
		AnsweredAt: s.now(),
		Source:     model.SourceTelegram,
		PromptID:   &prompt.ID,
		Number:     answer.Number,
		Boolean:    answer.Boolean,
		ChoiceID:   answer.ChoiceID,
		Text:       answer.Text,
		Latitude:   answer.Latitude,
		Longitude:  answer.Longitude,
	})
	if err != nil {
		return fmt.Errorf("storing the value of the prompt %s: %w", prompt.ID, err)
	}

	return nil
}

// ask sends the question of the prompt, and stores its message.
func (s *Service) ask(ctx context.Context, prompt *model.Prompt, asked *model.Question) error {
	return s.send(ctx, prompt, QuestionMessage(asked, PlaceOf(prompt), s.now()))
}

// send sends the message that asks the prompt, and stores it as the message of the
// prompt.
func (s *Service) send(ctx context.Context, prompt *model.Prompt, msg message.Message) error {
	id, err := s.messenger.Send(ctx, msg)
	if err != nil {
		return fmt.Errorf("sending the prompt %s: %w", prompt.ID, err)
	}

	return s.inTx(ctx, "storing the message of the prompt", func(tx *sqlx.Tx) error {
		return repository.NewPrompt(tx).SetMessage(ctx, prompt.ID, string(id))
	})
}

// closeClaim releases the claim of a question that claims one. A location question
// also sends the message after it.
func (s *Service) closeClaim(
	ctx context.Context,
	roundID string,
	asked *model.Question,
	messageID string,
	after message.Message,
) {
	if !asked.Type.ClaimsReply() {
		return
	}

	s.releaseClaim(ctx, roundID, messageID)

	if asked.Type != model.QuestionTypeLocation {
		return
	}

	if _, err := s.messenger.Send(ctx, after); err != nil {
		s.logFailure(ctx, "failed to send the message after a location", roundID, err)
	}
}

func (s *Service) releaseClaim(ctx context.Context, roundID string, messageID string) {
	if err := s.messenger.Release(ctx, message.ID(messageID)); err != nil {
		s.logFailure(ctx, "failed to release the claim of a question", roundID, err)
	}
}

func (s *Service) edit(ctx context.Context, roundID string, messageID string, text string) {
	s.editMarkup(ctx, roundID, messageID, text, nil)
}

func (s *Service) editMarkup(
	ctx context.Context,
	roundID string,
	messageID string,
	text string,
	buttons [][]message.Button,
) {
	if err := s.messenger.Edit(ctx, message.ID(messageID), text, buttons); err != nil {
		s.logFailure(ctx, "failed to edit a message of a round", roundID, err)
	}
}

func (s *Service) release(ctx context.Context, id message.ID) error {
	if err := s.messenger.Release(ctx, id); err != nil {
		return fmt.Errorf("releasing the claim: %w", err)
	}

	return nil
}

func (s *Service) logFailure(ctx context.Context, text string, roundID string, err error) {
	s.logger.ErrorContext(ctx, text,
		slog.String("user", pluginapi.ActingUserFromContext(ctx)),
		slog.String("round", roundID),
		slog.Any("error", err))
}

func (s *Service) inTx(ctx context.Context, action string, work func(tx *sqlx.Tx) error) error {
	if err := s.db.WithTx(ctx, work); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}

	return nil
}

// insertRounds stores one offered round for each check-in that fires, in the order
// of the plan, and answers the rounds that this run stored.
func insertRounds(ctx context.Context, tx *sqlx.Tx, plan Plan) ([]model.Round, error) {
	rounds := repository.NewRound(tx)
	prompts := repository.NewPrompt(tx)

	var fired []model.Round

	for _, checkin := range plan.Fire {
		round := model.Round{
			CheckinID:     &checkin.ID,
			CheckinName:   checkin.Name,
			OccurrenceAt:  plan.Moment,
			QuestionCount: len(checkin.QuestionIDs),
		}

		// A second run of the same occurrence stores no round.
		inserted, err := rounds.Insert(ctx, &round)
		if err != nil {
			return nil, fmt.Errorf("storing the round of the check-in %s: %w", checkin.ID, err)
		}

		if !inserted {
			continue
		}

		if err = prompts.InsertAll(ctx, round.ID, checkin.QuestionIDs); err != nil {
			return nil, fmt.Errorf("storing the prompts of the round %s: %w", round.ID, err)
		}

		fired = append(fired, round)
	}

	return fired, nil
}

func moveMarks(ctx context.Context, tx *sqlx.Tx, plan Plan) error {
	checkins := repository.NewCheckin(tx)

	ids := make([]string, 0, len(plan.Fire))
	for _, checkin := range plan.Fire {
		ids = append(ids, checkin.ID)
	}

	if err := checkins.SetFiresAfter(ctx, ids, plan.Moment); err != nil {
		return fmt.Errorf("moving the marks of the fired check-ins: %w", err)
	}

	for id, moment := range plan.Skip {
		if err := checkins.SetFiresAfter(ctx, []string{id}, moment); err != nil {
			return fmt.Errorf("moving the mark of the check-in %s: %w", id, err)
		}
	}

	return nil
}

// loadQuestion reads a question with its choices.
func loadQuestion(ctx context.Context, tx *sqlx.Tx, id string) (*model.Question, error) {
	questions, err := questionsByID(ctx, tx, []string{id})
	if err != nil {
		return nil, err
	}

	asked, ok := questions[id]
	if !ok {
		return nil, sql.ErrNoRows
	}

	return &asked, nil
}

// questionsByID reads the questions with their choices, by id.
func questionsByID(
	ctx context.Context,
	tx *sqlx.Tx,
	ids []string,
) (map[string]model.Question, error) {
	found, err := repository.NewQuestion(tx).GetMany(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("reading the questions: %w", err)
	}

	choices, err := repository.NewChoice(tx).ListFor(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("reading the choices: %w", err)
	}

	questions := make(map[string]model.Question, len(found))

	for _, question := range found {
		for _, choice := range choices {
			if choice.QuestionID == question.ID {
				question.Choices = append(question.Choices, choice)
			}
		}

		questions[question.ID] = question
	}

	return questions, nil
}

// settleChanging settles each changing prompt of the rounds back to its value, or
// to its skip. It answers the settled prompts, and the value of each by its prompt.
func settleChanging(
	ctx context.Context,
	tx *sqlx.Tx,
	roundIDs []string,
) ([]model.Prompt, map[string]*model.Value, error) {
	prompts := repository.NewPrompt(tx)

	all, err := prompts.ListOf(ctx, roundIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("listing the prompts of the rounds: %w", err)
	}

	var ids []string

	for _, prompt := range all {
		if prompt.State == model.PromptStateChanging {
			ids = append(ids, prompt.ID)
		}
	}

	if len(ids) == 0 {
		return nil, nil, nil
	}

	stored, err := repository.NewValue(tx).ListOfPrompts(ctx, ids)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the values of the changing prompts: %w", err)
	}

	values := make(map[string]*model.Value, len(stored))
	for index := range stored {
		values[*stored[index].PromptID] = &stored[index]
	}

	settled := make([]model.Prompt, 0, len(ids))

	for _, id := range ids {
		prompt, settleErr := prompts.Settle(ctx, id, settledState(values[id] == nil))
		if settleErr != nil {
			return nil, nil, fmt.Errorf("settling the prompt %s: %w", id, settleErr)
		}

		settled = append(settled, *prompt)
	}

	return settled, values, nil
}

// changingInstead answers the changing prompt of the round of a waiting or a
// changing prompt, or the prompt itself when no change is open.
func changingInstead(
	ctx context.Context,
	tx *sqlx.Tx,
	prompt *model.Prompt,
) (*model.Prompt, error) {
	if prompt.State != model.PromptStateWaiting {
		return prompt, nil
	}

	changing, err := repository.NewPrompt(tx).Changing(ctx, prompt.RoundID)

	switch {
	case err == nil:
		return changing, nil
	case errors.Is(err, sql.ErrNoRows):
		return prompt, nil
	default:
		return nil, fmt.Errorf(
			"finding the changing prompt of the round %s: %w",
			prompt.RoundID,
			err,
		)
	}
}

// waitingType answers the type of the question of the waiting prompt of the round,
// or the empty type when no prompt waits.
func waitingType(ctx context.Context, tx *sqlx.Tx, roundID string) (model.QuestionType, error) {
	prompts, err := repository.NewPrompt(tx).ListOf(ctx, []string{roundID})
	if err != nil {
		return "", fmt.Errorf("listing the prompts of the round %s: %w", roundID, err)
	}

	for _, prompt := range prompts {
		if prompt.State == model.PromptStateWaiting {
			asked, loadErr := loadQuestion(ctx, tx, prompt.QuestionID)
			if loadErr != nil {
				return "", loadErr
			}

			return asked.Type, nil
		}
	}

	return "", nil
}

func settledState(skip bool) model.PromptState {
	if skip {
		return model.PromptStateSkipped
	}

	return model.PromptStateAnswered
}

func afterText(skip bool) string {
	if skip {
		return LocationSkipped
	}

	return LocationSaved
}

func promptQuestions(prompts []model.Prompt) []string {
	ids := make([]string, 0, len(prompts))
	for _, prompt := range prompts {
		if !slices.Contains(ids, prompt.QuestionID) {
			ids = append(ids, prompt.QuestionID)
		}
	}

	return ids
}
