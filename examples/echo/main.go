// Пример echo-бота: отвечает текстом на каждое текстовое сообщение.
// Запуск: TBA_TOKEN=<токен> go run ./examples/echo
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	tba "github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

func main() {
	const (
		tplFatalClient = "Создание клиента: %v."
		tplStarted     = "Эхо-бот запущен: long polling."
	)

	var (
		api  *bot.API
		hnd  *handlers.Handlers
		flow *bot.UpdatesFlow
		sig  chan os.Signal
		err  error
	)

	if api, err = tba.NewBot(os.Getenv("TBA_TOKEN")); err != nil {
		log.Fatalf(tplFatalClient, err)
	}
	// Регистрация обработчика текстовых сообщений.
	hnd = tba.NewHandlers(api)
	hnd.MessageText(func(ctx handlers.BotContext, message *types.Message) error {
		_, err = ctx.API().SendMessage(bot.SendMessageRequest{
			ChatID: tba.Ref(types.ChatID{ID: message.Chat.ID}),
			Text:   message.Text,
		})

		return err
	})
	flow = hnd.StartPolling(bot.GetUpdatesRequest{})
	log.Println(tplStarted)
	// Ожидание сигнала завершения и остановка потока обновлений.
	sig = make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	flow.Stop()
}
