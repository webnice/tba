package testutil_test

import (
	"fmt"

	tba "github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/testutil"
	"github.com/webnice/tba/v11/types"
)

// ExampleMockHTTPClient Тест бота без сети: мок отвечает фикстурой Bot API и
// фиксирует принятые запросы.
func ExampleMockHTTPClient() {
	var (
		mock *testutil.MockHTTPClient
		api  *bot.API
		err  error
	)

	mock = testutil.NewMockHTTPClient().QueueJSON(testutil.FixtureMessage)
	api, _ = tba.NewBot("TOKEN", bot.WithHTTPClient(mock))
	if _, err = api.SendMessage(bot.SendMessageRequest{
		ChatID: tba.Ref(types.ChatID{ID: 100}),
		Text:   "привет",
	}); err != nil {
		fmt.Println("ошибка:", err)

		return
	}
	fmt.Println("принято запросов:", len(mock.Requests()))

	// Output: принято запросов: 1
}
