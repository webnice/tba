package handlers

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"sync"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

// Шаблон ошибки обработчика по умолчанию.
const tplHandlerError = "handlers: событие %q: %v."

// Event Идентификатор события Update Bot API.
type Event string

// subscription Подписка на событие: цепочка middleware и обработчик.
type subscription struct {
	middleware []MiddlewareFunc
	handler    eventHandler
}

// eventHandler Внутренний обработчик события с payload.
type eventHandler func(ctx Context, payload any) error

// MiddlewareFunc Общий middleware: обрабатывает контекст события и передаёт
// управление следующему звену вызовом next.
type MiddlewareFunc func(ctx Context, next func() error) error

// Handlers Диспетчер событий Update. Безопасен для конкурентной регистрации
// и обработки.
type Handlers struct {
	// api Клиент Bot API.
	api *bot.API
	// cfg Конфигурация диспетчера.
	cfg configuration
	// mux Защита подписок.
	mux sync.RWMutex
	// events Подписки по событиям.
	events map[Event][]subscription
	// defaultHandler Обработчик необработанных обновлений.
	defaultHandler *subscription
}

// Конфигурация диспетчера.
type configuration struct {
	// errorHandler Обработчик ошибок обработчиков; nil — запись в stderr.
	errorHandler func(ctx Context, err error)
}

// Option Функция настройки диспетчера.
type Option func(cfg *configuration)

// WithErrorHandler Регистрирует обработчик ошибок обработчиков: возвращаемые
// ошибки и паники обработчиков событий. По умолчанию ошибки пишутся в stderr.
func WithErrorHandler(fn func(ctx Context, err error)) (ret Option) {
	ret = func(cfg *configuration) {
		cfg.errorHandler = fn
	}

	return
}

// New Создаёт диспетчер событий поверх клиента Bot API.
func New(api *bot.API, opt ...Option) (ret *Handlers) {
	var (
		cur Option
	)

	ret = &Handlers{api: api, events: make(map[Event][]subscription)}
	for _, cur = range opt {
		cur(&ret.cfg)
	}

	return
}

// register Регистрация подписки на событие.
func (h *Handlers) register(event Event, handler eventHandler, mw []MiddlewareFunc) {
	h.mux.Lock()
	h.events[event] = append(h.events[event], subscription{middleware: mw, handler: handler})
	h.mux.Unlock()
}

// registerDefault Регистрация обработчика необработанных обновлений.
func (h *Handlers) registerDefault(handler eventHandler, mw []MiddlewareFunc) {
	h.mux.Lock()
	h.defaultHandler = &subscription{middleware: mw, handler: handler}
	h.mux.Unlock()
}

// Use Регистрирует общие middleware на все события.
func (h *Handlers) Use(mw ...MiddlewareFunc) {
	var (
		i int
	)

	h.mux.Lock()
	for i = range mw {
		h.events[eventMiddleware] = append(h.events[eventMiddleware], subscription{
			middleware: []MiddlewareFunc{mw[i]},
			handler:    func(Context, any) error { return nil },
		})
	}
	h.mux.Unlock()
}

// Default Регистрирует обработчик необработанных обновлений: события без
// подписчиков и неизвестные типы. Payload — *types.Update.
func (h *Handlers) Default(fn func(ctx Context, update *types.Update) error, mw ...MiddlewareFunc) {
	h.registerDefault(func(ctx Context, payload any) error {
		return fn(ctx, payload.(*types.Update))
	}, mw)
}

// eventMiddleware Служебное событие для хранения общих middleware.
const eventMiddleware Event = ""

// Process Прогон внешне принятого обновления через middleware и обработчики.
// Точка входа для приёма вручную: декодирование тела webhook и Process.
func (h *Handlers) Process(update *types.Update) {
	h.process(context.Background(), update)
}

// ProcessContext Прогон обновления через middleware и обработчики с заданным
// контекстом; точка входа для HTTP-приёмников webhook.
func (h *Handlers) ProcessContext(ctx context.Context, update *types.Update) {
	h.process(ctx, update)
}

// process Обработка обновления с заданным контекстом.
func (h *Handlers) process(ctx context.Context, update *types.Update) {
	var (
		ectx = &eventContext{Context: ctx, update: update, api: h.api.WithContext(ctx)}
	)

	// Panic recovery: падение обработчика не роняет процесс получения обновлений.
	defer func() {
		if rec := recover(); rec != nil {
			h.onError(ectx, fmt.Errorf("panic: %v", rec))
		}
	}()
	h.dispatch(ectx, update)
}

// onError Передача ошибки обработчика ошибок или запись в stderr.
func (h *Handlers) onError(ctx Context, err error) {
	if h.cfg.errorHandler != nil {
		h.cfg.errorHandler(ctx, err)
		return
	}
	log.Printf(tplHandlerError, ctx.Update().UpdateID, err)
}

// invoke Вызов цепочки подписок события: общие middleware, middleware
// подписки и обработчик. Ошибка обработчика передаётся в ErrorHandler и
// прерывает цепочку.
func (h *Handlers) invoke(ctx Context, event Event, payload any) (handled bool) {
	var (
		middleware []subscription
		subs       []subscription
		sub        subscription
		n          int
		err        error
	)

	h.mux.RLock()
	middleware = h.events[eventMiddleware]
	subs = h.events[event]
	h.mux.RUnlock()
	// Без подписчиков события цепочка не запускается: middleware «на все
	// события» выполняются только для событий с обработчиками.
	if len(subs) == 0 {
		return
	}
	// Объединение общих middleware и подписок события в новый слайс.
	chain := make([]subscription, 0, len(middleware)+len(subs))
	chain = append(chain, middleware...)
	chain = append(chain, subs...)
	for n = range chain {
		sub = chain[n]
		if err = h.run(ctx, sub, payload); err != nil {
			h.onError(ctx, err)
			return
		}
		handled = true
	}

	return
}

// run Выполнение подписки: middleware подписки вокруг обработчика.
func (h *Handlers) run(ctx Context, sub subscription, payload any) (err error) {
	var (
		handler = sub.handler
		n       int
	)

	for n = len(sub.middleware) - 1; n >= 0; n-- {
		handler = wrapMiddleware(sub.middleware[n], handler, ctx, payload)
	}
	err = handler(ctx, payload)

	return
}

// wrapMiddleware Оборачивание обработчика одним middleware.
func wrapMiddleware(mw MiddlewareFunc, handler eventHandler, ctx Context, payload any) eventHandler {
	return func(Context, any) error {
		return mw(ctx, func() error {
			return handler(ctx, payload)
		})
	}
}

// dispatch Диспетчеризация обновления по событию и подтипам контента.
func (h *Handlers) dispatch(ctx Context, update *types.Update) {
	var (
		sources = updateEventSources()
		src     eventSource
		payload any
		found   bool
		n       int
	)

	for n = range sources {
		src = sources[n]
		if payload, found = src.payload(update); !found {
			continue
		}
		// Подтипы контента для сообщений имеют приоритет над базовым событием.
		if src.message && h.invokeSubtypes(ctx, payload.(*types.Message)) {
			h.invokeTelegramUser(ctx, update)
			return
		}
		if h.invoke(ctx, src.event, payload) {
			h.invokeTelegramUser(ctx, update)
			return
		}
		// Событие без подписчиков: сквозное событие пользователя всё равно
		// вызывается, далее — обработчик необработанных обновлений.
		h.invokeTelegramUser(ctx, update)
		h.invokeDefault(ctx, update)
		return
	}
	// Неизвестный тип обновления.
	h.invokeTelegramUser(ctx, update)
	h.invokeDefault(ctx, update)
}

// invokeSubtypes Вызов подписчиков подтипов контента сообщения; возвращает
// признак обработки.
func (h *Handlers) invokeSubtypes(ctx Context, message *types.Message) (ret bool) {
	var (
		subs = subtypeSources()
		n    int
	)

	for n = range subs {
		if !subs[n].match(message) {
			continue
		}
		if h.invoke(ctx, subs[n].event, message) {
			return true
		}
	}

	return
}

// invokeDefault Вызов обработчика необработанных обновлений.
func (h *Handlers) invokeDefault(ctx Context, update *types.Update) {
	var (
		sub *subscription
		err error
	)

	h.mux.RLock()
	sub = h.defaultHandler
	h.mux.RUnlock()
	if sub == nil {
		return
	}
	if err = h.run(ctx, *sub, update); err != nil {
		h.onError(ctx, err)
	}
}

// invokeTelegramUser Вызов сквозного события пользователя для обновлений,
// несущих объект User.
func (h *Handlers) invokeTelegramUser(ctx Context, update *types.Update) {
	var (
		user *types.User
	)

	if user = userOf(update); user == nil {
		return
	}
	h.invoke(ctx, EventTelegramUser, user)
}

// isZeroValue Проверка нулевого значения структуры.
func isZeroValue(v any) (ret bool) {
	ret = reflect.ValueOf(v).IsZero()

	return
}
