// Пример приёма оплаты: выставление счёта и обработка предварительного
// запроса оплаты. Приём платежей требует включённого провайдера у BotFather.
// Запуск: TBA_TOKEN=<токен> TBA_PAYMENTS_TOKEN=<токен провайдера> go run ./examples/payments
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
		api         *bot.API
		hnd         *handlers.Handlers
		flow        *bot.UpdatesFlow
		sig         chan os.Signal
		providerTok string
		err         error
	)

	if api, err = tba.NewBot(os.Getenv("TBA_TOKEN")); err != nil {
		log.Fatalf(tplFatalClient, err)
	}
	providerTok = os.Getenv("TBA_PAYMENTS_TOKEN")
	hnd = tba.NewHandlers(api)
	// Команда /buy выставляет счёт.
	hnd.MessageText(func(ctx handlers.BotContext, message *types.Message) error {
		if message.Text != "/buy" {
			return nil
		}
		_, err = ctx.API().SendInvoice(bot.SendInvoiceRequest{
			ChatID:        types.ChatID{ID: message.Chat.ID},
			Title:         "Тестовый товар",
			Description:   "Описание тестового товара.",
			Payload:       "test-payload",
			Currency:      "XTR",
			Prices:        []types.LabeledPrice{{Label: "Товар", Amount: 100}},
			ProviderToken: tba.Ref(providerTok),
			ReplyMarkup:   &types.InlineKeyboardMarkup{InlineKeyboard: [][]types.InlineKeyboardButton{{{Text: "Оплатить", Pay: true}}}},
		})

		return err
	})
	// Предварительный запрос оплаты: проверка заказа перед списанием.
	hnd.PreCheckoutQuery(func(ctx handlers.BotContext, query *types.PreCheckoutQuery) error {
		err = ctx.API().AnswerPreCheckoutQuery(bot.AnswerPreCheckoutQueryRequest{
			PreCheckoutQueryID: query.ID,
			Ok:                 true,
		})

		return err
	})
	flow = hnd.StartPolling(bot.GetUpdatesRequest{})
	log.Println("Бот оплаты запущен: long polling.")
	sig = make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	flow.Stop()
}
