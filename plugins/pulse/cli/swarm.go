package cli

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/swarm"
)

const (
	flagUser = "user"
	flagFrom = "from"
	flagTo   = "to"
)

var errReversedDays = errors.New("the first day is after the last day")

// SwarmBackfill is the command that records the Swarm check-ins of one person for an
// earlier period.
type SwarmBackfill struct {
	logger *slog.Logger
	swarm  *swarm.Service

	user     string
	fromText string
	toText   string
	from     time.Time
	to       time.Time
}

// NewSwarmBackfill creates a SwarmBackfill.
func NewSwarmBackfill(logger *slog.Logger, service *swarm.Service) *SwarmBackfill {
	return &SwarmBackfill{
		logger: logger.With(
			slog.String("component", "command"),
			slog.String("command", "swarm backfill"),
		),
		swarm: service,
	}
}

// NewSwarmCommand returns the group swarm that holds the backfill.
func NewSwarmCommand(backfill *SwarmBackfill) *cobra.Command {
	group := &cobra.Command{
		Use:   "swarm",
		Short: "Work with the Swarm check-ins of a person",
		Args:  cobra.NoArgs,
	}
	group.AddCommand(backfill.Command())

	return group
}

// Command returns the cobra command of the backfill.
func (b *SwarmBackfill) Command() *cobra.Command {
	command := &cobra.Command{
		Use:   "backfill",
		Short: "Record the Swarm check-ins of one person for a period",
		Long: "Record the Swarm check-ins of one connected person from the first day to " +
			"the last, both included. The days are in UTC.",
		Args:    cobra.NoArgs,
		PreRunE: b.prepare,
		RunE:    b.run,
	}

	flags := command.Flags()
	flags.StringVar(&b.user, flagUser, "", "the identifier of the user")
	flags.StringVar(&b.fromText, flagFrom, "", "the first day, YYYY-MM-DD, in UTC")
	flags.StringVar(&b.toText, flagTo, "", "the last day, YYYY-MM-DD, in UTC")

	for _, name := range []string{flagUser, flagFrom, flagTo} {
		_ = command.MarkFlagRequired(name)
	}

	return command
}

func (b *SwarmBackfill) prepare(*cobra.Command, []string) error {
	if _, err := uuid.Parse(b.user); err != nil {
		return fmt.Errorf("reading --%s: %w", flagUser, err)
	}

	from, err := time.Parse(time.DateOnly, b.fromText)
	if err != nil {
		return fmt.Errorf("reading --%s: %w", flagFrom, err)
	}

	to, err := time.Parse(time.DateOnly, b.toText)
	if err != nil {
		return fmt.Errorf("reading --%s: %w", flagTo, err)
	}

	if from.After(to) {
		return fmt.Errorf("reading --%s and --%s: %w", flagFrom, flagTo, errReversedDays)
	}

	b.from, b.to = from, to

	return nil
}

func (b *SwarmBackfill) run(cmd *cobra.Command, _ []string) error {
	ctx := pluginapi.ContextWithActingUser(cmd.Context(), b.user)

	result, err := b.swarm.Backfill(ctx, b.logger, b.from, b.to)
	if err != nil {
		return fmt.Errorf("backfilling %s to %s: %w", b.fromText, b.toText, err)
	}

	if _, err = fmt.Fprintf(
		cmd.OutOrStdout(),
		"Recorded %d Swarm check-ins of %s to %s (%d read).\n",
		result.Recorded,
		b.fromText,
		b.toText,
		result.Read,
	); err != nil {
		return fmt.Errorf("writing the result: %w", err)
	}

	return nil
}
