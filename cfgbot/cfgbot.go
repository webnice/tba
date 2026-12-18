package cfgbot

import (
	"runtime/debug"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

// New Конструктор объекта сущности пакета, возвращается интерфейс пакета.
func New(opt ...Option) (ret Interface) {
	var (
		cur Option
		b   *impl
	)

	b = &impl{
		log:    nopLogger{},
		msgInp: make(chan *types.Update, inputChannelBufferSize),
	}
	for _, cur = range opt {
		if cur != nil {
			cur(b)
		}
	}

	return b
}

// WithLogger Установка журнала событий жизненного цикла бота.
func WithLogger(log Logger) (ret Option) {
	ret = func(b *impl) {
		if log != nil {
			b.log = log
		}
	}

	return
}

// WithHTTPClient Установка пользовательского HTTP-клиента для вызовов Bot API.
// Несовместима с полями Proxy и NetworkFamily конфигурации (см. bot.WithHTTPClient).
func WithHTTPClient(client bot.HTTPClient) (ret Option) {
	ret = func(b *impl) {
		b.httpClient = client
	}

	return
}

// WithSetup Регистрация функции настройки диспетчера событий.
// Функция вызывается в Start после создания диспетчера и подключения общих
// middleware, до авторизации и запуска приёма обновлений.
func WithSetup(fn func(*handlers.Handlers)) (ret Option) {
	ret = func(b *impl) {
		if fn != nil {
			b.setup = append(b.setup, fn)
		}
	}

	return
}

// Use Подключение общих промежуточных обработчиков событий.
func (b *impl) Use(middlewares ...handlers.MiddlewareFunc) {
	b.mux.Lock()
	defer b.mux.Unlock()
	b.middlewares = append(b.middlewares, middlewares...)
}

// API Доступ к объекту клиента Bot API.
func (b *impl) API() (ret *bot.API) {
	b.mux.RLock()
	defer b.mux.RUnlock()

	return b.api
}

// Handlers Доступ к диспетчеру событий телеграм бота.
func (b *impl) Handlers() (ret *handlers.Handlers) {
	b.mux.RLock()
	defer b.mux.RUnlock()

	return b.hnd
}

// BotUser Информация о боте, полученная при авторизации.
func (b *impl) BotUser() (ret types.BotFullInfo) {
	b.mux.RLock()
	defer b.mux.RUnlock()

	return b.botUser
}

// IsReady Флаг готовности телеграм бота к работе.
func (b *impl) IsReady() (ret bool) {
	b.mux.RLock()
	defer b.mux.RUnlock()

	return b.botReady
}

// Errors Справочник ошибок пакета.
func (b *impl) Errors() *Error { return Errors() }

// Printf Реализация интерфейса bot.Logger.
func (b *impl) Printf(format string, args ...any) { b.log.Warningf(format, args...) }

// RecoveryMiddleware Промежуточный обработчик перехвата паник со стеком вызовов.
func (b *impl) RecoveryMiddleware() (ret handlers.MiddlewareFunc) {
	ret = func(ctx handlers.Context, next handlers.NextFunc) (err error) {
		var rec any

		// Перехват паники с сохранением стека вызовов.
		defer func() {
			rec = recover()
			if rec != nil {
				err = b.Errors().Panic.Bind(rec, string(debug.Stack()))
			}
		}()
		err = next(ctx)

		return
	}

	return
}
