// Пример бизнес-подключения: обработка новых подключений бизнес-аккаунтов
// и сообщений, полученных через бизнес-подключение.
// Запуск: TBA_TOKEN=<токен> go run ./examples/business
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
	const tplFatalClient = "Создание клиента: %v."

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
	hnd = tba.NewHandlers(api)
	// Новое бизнес-подключение.
	hnd.BusinessConnection(func(ctx handlers.BotContext, connection *types.BusinessConnection) error {
		log.Printf("Подключён бизнес-аккаунт: id=%q user_id=%d.", connection.ID, connection.UserChatID)

		return nil
	})
	// Сообщение через бизнес-подключение: автоответчик.
	hnd.BusinessMessage(func(ctx handlers.BotContext, message *types.Message) error {
		if message.Text == "" {
			return nil
		}
		_, err = ctx.API().SendMessage(bot.SendMessageRequest{
			ChatID:               tba.Ref(types.ChatID{ID: message.Chat.ID}),
			Text:                 "Бизнес-автоответ: сообщение получено.",
			BusinessConnectionID: tba.Ref(message.BusinessConnectionID),
		})

		return err
	})
	flow = hnd.StartPolling(bot.GetUpdatesRequest{})
	log.Println("Бизнес-бот запущен: long polling.")
	sig = make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	flow.Stop()
}
