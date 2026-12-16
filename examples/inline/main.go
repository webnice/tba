// Пример inline-режима: ответ на inline-запрос списком статей.
// Запуск: TBA_TOKEN=<токен> go run ./examples/inline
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
	hnd.InlineQuery(func(ctx handlers.BotContext, query *types.InlineQuery) error {
		err = ctx.API().AnswerInlineQuery(bot.AnswerInlineQueryRequest{
			InlineQueryID: query.ID,
			Results: []types.InlineQueryResult{
				&types.InlineQueryResultArticle{
					Type:  "article",
					ID:    "1",
					Title: "Первый результат",
					InputMessageContent: &types.InputTextMessageContent{
						MessageText: "выбран первый результат",
					},
				},
			},
			CacheTime: tba.Ref(int64(60)),
		})

		return err
	})
	flow = hnd.StartPolling(bot.GetUpdatesRequest{})
	log.Println("Inline-бот запущен: long polling.")
	sig = make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	flow.Stop()
}
