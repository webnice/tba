// Пример клавиатур: reply-клавиатура с кнопками и inline-клавиатура
// с обработкой нажатий через CallbackQuery.
// Запуск: TBA_TOKEN=<токен> go run ./examples/keyboards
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
	// Reply-клавиатура: команда /start.
	hnd.MessageText(func(ctx handlers.BotContext, message *types.Message) error {
		if message.Text != "/start" {
			return nil
		}
		_, err = ctx.API().SendMessage(bot.SendMessageRequest{
			ChatID: tba.Ref(types.ChatID{ID: message.Chat.ID}),
			Text:   "Выберите действие:",
			ReplyMarkup: types.ReplyKeyboardMarkup{
				Keyboard: [][]types.KeyboardButton{
					{{Text: "Статус"}, {Text: "Помощь"}},
				},
				ResizeKeyboard: true,
			},
		})

		return err
	})
	// Inline-клавиатура с обработкой нажатий.
	hnd.MessageText(func(ctx handlers.BotContext, message *types.Message) error {
		if message.Text != "/panel" {
			return nil
		}
		_, err = ctx.API().SendMessage(bot.SendMessageRequest{
			ChatID: tba.Ref(types.ChatID{ID: message.Chat.ID}),
			Text:   "Панель управления:",
			ReplyMarkup: types.InlineKeyboardMarkup{
				InlineKeyboard: [][]types.InlineKeyboardButton{
					{
						{Text: "Включить", CallbackData: "on"},
						{Text: "Выключить", CallbackData: "off"},
					},
				},
			},
		})

		return err
	})
	// Ответ на нажатие inline-кнопки.
	hnd.CallbackQuery(func(ctx handlers.BotContext, query *types.CallbackQuery) error {
		var text string

		switch query.Data {
		case "on":
			text = "Включено."
		case "off":
			text = "Выключено."
		default:
			text = "Неизвестная команда."
		}
		if err = ctx.API().AnswerCallbackQuery(bot.AnswerCallbackQueryRequest{
			CallbackQueryID: query.ID,
			Text:            tba.Ref(text),
		}); err != nil {
			return err
		}
		if query.Message == nil {
			return nil
		}
		if msg, ok := query.Message.(types.Message); ok {
			_, err = ctx.API().SendMessage(bot.SendMessageRequest{
				ChatID: tba.Ref(types.ChatID{ID: msg.Chat.ID}),
				Text:   text,
			})
		}

		return err
	})
	flow = hnd.StartPolling(bot.GetUpdatesRequest{})
	log.Println("Бот с клавиатурами запущен: long polling.")
	sig = make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	flow.Stop()
}
