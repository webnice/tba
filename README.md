# tba

[![PkgGoDev](https://pkg.go.dev/badge/github.com/webnice/tba/v11)](https://pkg.go.dev/github.com/webnice/tba/v11)
[![Coverage Status](https://coveralls.io/repos/github/webnice/tba/badge.svg?branch=master)](https://coveralls.io/github/webnice/tba?branch=master)

Библиотека привязок Telegram Bot API и Client API для Go.

## Описание

`tba` — это единая библиотека для разработки Telegram-ботов и
пользовательских клиентов на Go. Пакет `bot` содержит полный набор методов
Telegram Bot API с типами, собранными по официальной документации; пакет
`client` — клиент Telegram Client API (MTProto) поверх `github.com/gotd/td`;
пакет `handlers` предоставляет единую модель регистрации обработчиков
событий и middleware для бота и клиента.

### Особенности

- Полное покрытие Bot API 10.5: 195 методов, типы с JSON-сериализацией по
  документации;
- Клиент MTProto: авторизация по номеру телефона и по токену бота, файловые
  сессии, SOCKS5 и MTProto-прокси, выбор сетевого стека IPv4/IPv6;
- Единый API вызова: методы принимают request-структуру по значению,
  контекст передаётся связанным handle `api.WithContext(ctx)`;
- Обработчики событий: регистрация функций на любые обновления Bot API,
  цепочки middleware, long polling и webhook-контроллер;
- Файлы единым типом `types.File`: идентификатор, URL, путь, байты, reader;
- Пакет `testutil`: мок HTTP-клиента и фикстуры ответов для тестов ботов без
  сети;
- Интеграционное тестирование реальными вызовами Telegram Bot API с реестром
  подтверждённых методов (см. раздел «Интеграционные тесты»);
- Машиночитаемая схема Bot API (`schema/bot-api.json`) и OpenAPI 3.1
  спецификация (`openapi/bot-api.json`) для кодогенерации клиентов на других
  языках.

## Требования

- Go 1.26 или новее;
- Для клиента MTProto: доступ к серверам Telegram (при ограничениях сети —
  SOCKS5- или MTProto-прокси).

## Установка

```bash
go get github.com/webnice/tba/v11
```

Подключение:

```go
import (
	tba "github.com/webnice/tba/v11"
)
```

### Зависимости

- `github.com/gotd/td` — реализация MTProto для пакета `client` (транзитивно
  подтягивает зависимости gotd: nhooyr.io/websocket, go.uber.org/zap и др.);
- пакет `bot` и типы зависят только от стандартной библиотеки Go.

## Матрица версий

| Версия tba | Bot API | MTProto Layer | gotd/td  | Go   |
|------------|---------|---------------|----------|------|
| v11.1.2    | 10.5    | 237           | v0.180.0 | 1.26 |

Программная сверка: `tba.Version()` — версия библиотеки,
`(*bot.API).Version()` — версия Bot API, `(*client.API).Version()` —
версия gotd/td и номер слоя MTProto.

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
	client.WithProxy("socks5://203.0.113.10:1080"),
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

- Пакет `bot` — клиент Bot API: 195 методов, long polling, webhook,
  загрузка файлов, лимитеры и повторы при превышении частоты.
- Пакет `client` — клиент Client API поверх `github.com/gotd/td`:
  аутентификация пользователя и бота, сессии, прокси. Опции конструктора —
  функции пакета `client` (`client.WithSessionDir`, `client.WithProxy`,
  `client.WithNetworkFamily`, `client.WithMTProxy`, `client.WithResolver`,
  `client.WithLogger`).
- Пакет `types` — типы Bot API с JSON-сериализацией по документации.
- Пакет `cfgbot` — конфигурация и жизненный цикл телеграм бота: авторизация
  с ожиданием `Logged out`, long polling и webhook, обработка файла-флага
  `LogOut`, перехват паник.
- Пакет `handlers` — единая модель событий и middleware для бота и клиента;
  подпакеты `handlers/chi` (контроллер webhook для маршрутизатора chi) и
  `handlers/middleware` (готовые middleware).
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

## Middleware и передача данных в контексте

Общие middleware регистрируются через `hnd.Use(...)` и оборачивают каждый
обработчик события (включая подтипы сообщений и `Default`) до middleware
конкретной подписки. Если middleware не вызывает `next(ctx)`, выполнение
обработчика прерывается. Передача значений, отмены или дедлайна следующим
звеньям выполняется через производный контекст (`handlers.WithValue`,
`handlers.WithContext`); связанный handle `ctx.API()` наследует этот контекст:

```go
hnd.Use(func(ctx handlers.Context, next handlers.NextFunc) error {
	return next(handlers.WithValue(ctx, userKey, loadUser(ctx.SenderID())))
})
```

## Примеры

Работающие программы в директории `examples/`:

| Пример      | Что показывает                                  |
|-------------|--------------------------------------------------|
| `echo`      | echo-бот на long polling                        |
| `webhook`   | приём обновлений через HTTP с секретным токеном |
| `files`     | отправка файлов: путь, байты, reader, file_id   |
| `inline`    | ответы на inline-запросы                        |
| `keyboards` | reply- и inline-клавиатуры, обработка нажатий   |
| `payments`  | выставление счёта и обработка оплаты            |
| `business`  | бизнес-подключение и автоответчик               |

## Тестирование

### Мок без сети

Пакет `testutil` отвечает на вызовы клиента без сети:

```go
mock := testutil.NewMockHTTPClient().QueueJSON(testutil.FixtureMessage)
api, _ := tba.NewBot("TOKEN", bot.WithHTTPClient(mock))
```

## Спецификации

- `schema/bot-api.json` — машиночитаемая схема Bot API (автогенерация).
- `openapi/bot-api.json` — OpenAPI 3.1 спецификация: кодогенерация клиентов
  на других языках, авто-документация, мок-серверы. Генератор:
  `go run ./tools/openapigen`.

## Инструкция миграции

Переход с tba v10 описан в инструкции миграции: [МИГРАЦИЯ-v10-v11.md](МИГРАЦИЯ-v10-v11.md).

## Интеграционные тесты

Реестр интеграционных тестов ведётся в проекте webnice-tba: для методов Bot
API выполняются реальные вызовы Telegram Bot API (при ограничениях сети —
через SOCKS5-прокси или собственный шлюз Bot API). Успешно проверенные
методы фиксируются в реестре и становятся «запечатанными»: для них юнит-
тесты не изменяются, повторные интеграционные прогоны запрещены; повторное
тестирование допускается только при изменении метода в Bot API.

**Статус реестра: подтверждено интеграционными тестами 171 из 195 методов
Bot API 10.5.** Запечатанные методы перечислены в
`bot/integration_sealed_test.go`.

Методы без интеграционного покрытия (24):

| Группа                       | Методы                                                                 | Причина                                                                                          |
|------------------------------|------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------|
| Звёзды и подарки бизнеса     | `transferBusinessAccountStars`, `upgradeGift`, `transferGift`          | Отложено: Telegram временно запрещает бизнес-ботам операции с подарками и звёздами               |
|                              | `getUniqueGift`                                                        | Отложено: нет доступного уникального подарка для проверки                                        |
|                              | `setBusinessAccountGiftSettings`                                       | Отложено: ограничение Telegram для бизнес-ботов                                                  |
|                              | `deleteBusinessAccountGift`                                            | Невозможно выполнить: операция необратимо удаляет реальный подарок                               |
| Подписки                     | `editUserStarSubscription`                                             | Отложено: подписочные инвойсы бизнес-боту отклоняются Telegram                                   |
| Виджеты                      | `answerWidgetQuery`, `editMessageWidgetData`, `editSharedWidgetData`, `sendSharedWidget`, `sendWidget` | Отложено: Telegram отклоняет виджеты у любого бота (`INPUT_MEDIA_WIDGET_NOT_ALLOWED`, проверено на бизнес- и обычном боте) |
| Верификация                  | `verifyUser`, `verifyChat`, `removeUserVerification`, `removeChatVerification` | Невозможно выполнить: методы недоступны без подтверждённого бизнес-аккаунта                      |
| Запросы вступления           | `answerChatJoinRequestQuery`, `sendChatJoinRequestWebApp`              | Невозможно выполнить: сценарий защищён серверным стражом Telegram                                |
| Истории и каналы             | `repostStory`, `checkBusinessAccountUsername`                          | Отложено: `checkBusinessAccountUsername` не развёрнут Telegram; `repostStory` требует два бизнес-аккаунта под одним ботом |
| Стикеры групп                | `setChatStickerSet`, `deleteChatStickerSet`                            | Отложено: Telegram требует большее число участников группы (`PARTICIPANTS_TOO_FEW`)              |
| Подарок Premium              | `giftPremiumSubscription`                                              | Отложено: операция требует значительного расхода Telegram Stars, песочницы нет, нет возврата средств              |

Для всех методов группы «Отложено» подготовлены тестовые сценарии:
разблокировка потребует только повторного прогона.

## Лицензия

© WEB NICE, распространяется под [лицензией MIT](LICENSE).
