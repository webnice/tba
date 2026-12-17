package bot_test

import (
	"fmt"

	tba "github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/testutil"
	"github.com/webnice/tba/v11/types"
)

// ExampleAPI_SendMessage Отправка текстового сообщения через мок
// HTTP-клиента пакета testutil.
func ExampleAPI_SendMessage() {
	var (
		api *bot.API
		msg types.Message
		err error
	)

	api, _ = tba.NewBot("TOKEN", bot.WithHTTPClient(testutil.NewMockHTTPClient().QueueJSON(testutil.FixtureMessage)))
	if msg, err = api.SendMessage(bot.SendMessageRequest{
		ChatID: tba.Ref(types.ChatID{ID: 100}),
		Text:   "привет",
	}); err != nil {
		fmt.Println("ошибка:", err)

		return
	}
	fmt.Println(msg.Chat.ID, msg.Text)

	// Output: 100 привет
}
