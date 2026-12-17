// Пример webhook-бота: приём обновлений через HTTP-эндпоинт с секретным токеном.
// Запуск: TBA_TOKEN=<токен> TBA_WEBHOOK_URL=<https://example.com/webhook> go run ./examples/webhook
package main

import (
	"log"
	"net/http"
	"os"

	tba "github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

func main() {
	const (
		tplFatalClient  = "Создание клиента: %v."
		tplFatalWebhook = "Установка webhook: %v."
		tplListen       = "Webhook-бот слушает порт :8080, путь /webhook."
		tplFatalListen  = "Остановка сервера: %v."
	)

	var (
		api     *bot.API
		hnd     *handlers.Handlers
		webhook string
		err     error
	)

	if api, err = tba.NewBot(os.Getenv("TBA_TOKEN")); err != nil {
		log.Fatalf(tplFatalClient, err)
	}
	// Установка адреса webhook на стороне Telegram.
	webhook = os.Getenv("TBA_WEBHOOK_URL")
	if err = api.SetWebhook(bot.SetWebhookRequest{URL: webhook}); err != nil {
		log.Fatalf(tplFatalWebhook, err)
	}
	// Регистрация обработчика и HTTP-приёмник с проверкой секретного токена.
	hnd = tba.NewHandlers(api)
	hnd.MessageText(func(ctx handlers.BotContext, message *types.Message) error {
		_, err = ctx.API().SendMessage(bot.SendMessageRequest{
			ChatID: tba.Ref(types.ChatID{ID: message.Chat.ID}),
			Text:   "принято: " + message.Text,
		})

		return err
	})
	http.Handle("/webhook", hnd.WebhookHandler(handlers.WithSecretToken(os.Getenv("TBA_SECRET"))))
	log.Println(tplListen)
	if err = http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf(tplFatalListen, err)
	}
}
