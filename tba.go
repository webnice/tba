package tba

import (
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/client"
	"github.com/webnice/tba/v11/handlers"
)

// NewBot Создаёт клиент Bot API по токену бота и необязательным опциям.
// Сетевые вызовы не выполняются.
func NewBot(token string, opt ...bot.Option) (api *bot.API, err error) {
	api, err = bot.New(token, opt...)

	return
}

// NewClient Создаёт клиент Client API по идентификатору и хэшу приложения
// и необязательным опциям.
func NewClient(appID int, appHash string, opt ...client.Option) (api *client.API, err error) {
	api, err = client.NewClient(appID, appHash, opt...)

	return
}

// NewHandlers Создаёт диспетчер событий поверх клиента Bot API.
func NewHandlers(api *bot.API, opt ...handlers.Option) (hnd *handlers.Handlers) {
	hnd = handlers.New(api, opt...)

	return
}

// Ref Возвращает указатель на значение; помощник для заполнения
// необязательных pointer-полей request-структур.
func Ref[T any](v T) *T { return &v }
