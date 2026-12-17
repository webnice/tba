package handlers_test

import (
	"fmt"
	"time"

	tba "github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/testutil"
	"github.com/webnice/tba/v11/types"
)

// ExampleHandlers_Process Диспетчеризация внешне принятого обновления через
// зарегистрированные обработчики.
func ExampleHandlers_Process() {
	var (
		api *bot.API
		hnd *handlers.Handlers
		err error
	)

	api, _ = tba.NewBot("TOKEN", bot.WithHTTPClient(testutil.NewMockHTTPClient().QueueJSON(testutil.FixtureMessage)))
	hnd = tba.NewHandlers(api)
	hnd.MessageText(func(ctx handlers.BotContext, message *types.Message) error {
		_, err = ctx.API().SendMessage(bot.SendMessageRequest{
			ChatID: tba.Ref(types.ChatID{ID: ctx.ChatID()}),
			Text:   "ответ на: " + ctx.Text(),
		})

		return err
	})
	hnd.Process(&types.Update{UpdateID: 1, Message: &types.Message{
		MessageID: 1,
		Date:      types.Time{Time: time.Unix(1700000000, 0).UTC()},
		Text:      "привет",
		Chat:      types.Chat{ID: 100, Type: "private"},
	}})
	fmt.Println("обработано, ошибок:", err)

	// Output: обработано, ошибок: <nil>
}
