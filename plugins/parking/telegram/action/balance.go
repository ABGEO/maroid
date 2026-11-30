package action

import (
	"fmt"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/parking/permission"
	"github.com/abgeo/maroid/plugins/parking/service"
)

// Balance is the bot action that answers the parking balance and the free parking
// left for today.
type Balance struct {
	apiClientSvc service.APIClientService
	answers      *Notice
}

var _ pluginapi.TelegramAction = (*Balance)(nil)

// NewBalance creates a new Balance.
func NewBalance(
	apiClientSvc service.APIClientService,
	answers *Notice,
) *Balance {
	return &Balance{
		apiClientSvc: apiClientSvc,
		answers:      answers,
	}
}

// Meta returns the metadata for the command.
func (c *Balance) Meta() pluginapi.TelegramActionMeta {
	return pluginapi.TelegramActionMeta{
		ID:         "balance",
		Label:      "Balance",
		Permission: permission.SessionsRead,
	}
}

// Run processes the command.
func (c *Balance) Run(ctx *th.Context, update telego.Update) error {
	person, err := c.apiClientSvc.GetPerson(ctx.Context())
	if err != nil {
		return replyFailure(ctx, update, c.answers, fmt.Errorf("fetching person: %w", err))
	}

	text := fmt.Sprintf(
		"<b>%s %s</b>\n\n"+
			"Balance: <b>%.2f GEL</b>\n"+
			"Daily free parking left: <b>%d</b>",
		person.FirstName,
		person.LastName,
		person.BalanceAmount,
		person.DailyFreeParkingLeft,
	)

	return sendMessage(ctx, update, text)
}
