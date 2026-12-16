# tba — Telegram Bot API и Client API для Go

Библиотека привязок **Telegram Bot API** с единым интерфейсом для ботов и
**Client API (MTProto)** для пользовательских приложений. Полное покрытие
Bot API, типы, сгенерированные по документации, минимум зависимостей.

Модуль: `github.com/webnice/tba/v11`.

## Матрица версий

| Версия tba | Bot API | MTProto Layer | gotd/td | Go  |
|------------|---------|---------------|---------|-----|
| v11.0.0    | 10.5    | 237           | v0.180.0 | 1.26 |

Программная сверка: `tba.Version()` — версия библиотеки,
`(*bot.API).Version()` — версия Bot API, `(*client.API).Version()` —
версия gotd/td и номер Layer.

## Быстрый старт: бот

```go
package main

import (
	"log"
	"os"

	tba "github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

func main() {
	api, err := tba.NewBot(os.Getenv("TBA_TOKEN"))
	if err != nil {
		log.Fatalf("Создание клиента: %v.", err)
	}
	hnd := tba.NewHandlers(api)
	hnd.MessageText(func(ctx handlers.BotContext, message *types.Message) error {
		_, err = ctx.API().SendMessage(bot.SendMessageRequest{
			ChatID: tba.Ref(types.ChatID{ID: message.Chat.ID}),
			Text:   message.Text,
		})

		return err
	})
	flow := hnd.StartPolling(bot.GetUpdatesRequest{})
	defer flow.Stop()
	<-make(chan struct{}) // ожидание завершения процесса
}
```

## Быстрый старт: клиент (MTProto)

```go
cli, err := tba.NewClient(appID, appHash,
	client.WithSessionDir("~/.tba"),
	client.WithProxy("socks5://192.168.1.75:10801"),
)
if err != nil {
	log.Fatalf("Создание клиента: %v.", err)
}
err = cli.Run(func(ctx context.Context) error {
	if err = cli.Auth().IfNecessary(ctx, phone, codeFunc, passwordFunc); err != nil {
		return err
	}
	hnd := tba.NewClientHandlers(cli)
	hnd.MessageText(func(ctx handlers.ClientContext, message *tg.Message) error {
		log.Println(ctx.Text())

		return nil
	})

	return hnd.Run(ctx)
})
```

## Устройство библиотеки

- Пакет `bot` — клиент Bot API: 194 метода, long polling, webhook,
  загрузка файлов, лимитеры и повторы.
- Пакет `client` — клиент Client API поверх `github.com/gotd/td`:
  аутентификация пользователя и бота, сессии, прокси и MTProto-прокси.
  Опции конструктора — функции пакета `client` (`client.WithSessionDir`,
  `client.WithProxy`, `client.WithNetworkFamily`, `client.WithMTProxy`,
  `client.WithResolver`, `client.WithLogger`).
- Пакет `types` — 426 типов Bot API с JSON-сериализацией по документации.
- Пакет `handlers` — единая модель событий и middleware для бота и клиента;
  подпакеты `handlers/chi` (контроллер webhook) и `handlers/middleware`
  (готовые middleware).
- Пакет `testutil` — мок HTTP-клиента и фикстуры ответов для тестов ботов.
- Корень модуля — фасад: `tba.NewBot`, `tba.NewClient`, `tba.NewHandlers`,
  `tba.NewClientHandlers`, `tba.Ref`, `tba.Version`.

## Вызовы методов

Каждый метод API принимает request-структуру по значению и возвращает
доменный тип; контекст передаётся не аргументом, а связанным handle:

```go
api.WithContext(ctx).SendMessage(bot.SendMessageRequest{
	ChatID: tba.Ref(types.ChatID{ID: 100}),
	Text:   "привет",
})
```

Файлы — единый тип `types.File`: `FileID`, `FileURL`, `FileFromPath`,
`FileFromBytes`, `FileFromReader`.

## Примеры

Работающие программы в директории `examples/`:

| Пример        | Что показывает                                  |
|---------------|--------------------------------------------------|
| `echo`        | echo-бот на long polling                        |
| `webhook`     | приём обновлений через HTTP с секретным токеном |
| `files`       | отправка файлов: путь, байты, reader, file_id   |
| `inline`      | ответы на inline-запросы                        |
| `keyboards`   | reply- и inline-клавиатуры, обработка нажатий   |
| `payments`    | выставление счёта и обработка оплаты            |
| `business`    | бизнес-подключение и автоответчик               |

## Тестирование ботов

Пакет `testutil` отвечает на вызовы клиента без сети:

```go
mock := testutil.NewMockHTTPClient().QueueJSON(testutil.FixtureMessage)
api, _ := tba.NewBot("TOKEN", bot.WithHTTPClient(mock))
```

## Спецификации

- `schema/bot-api.json` — машиночитаемая схема Bot API (автогенерация).
- `openapi/bot-api.json` — OpenAPI 3.1 спецификация: кодген клиентов на
  других языках, авто-документация, мок-серверы. Генератор:
  `go run ./tools/openapigen`.

## Инструкция миграции

Переход с tba v10 описан в инструкции миграции: `МИГРАЦИЯ-v10-v11.md`
(этап Л).
