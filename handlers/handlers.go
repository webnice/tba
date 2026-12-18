package handlers

import (
	"context"
	"fmt"
	"log"
	"slices"
	"sync"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

// Шаблон ошибки обработчика по умолчанию.
const tplHandlerError = "handlers: событие обновления %d: %v"

// Event Идентификатор события.
type Event string

// Подписка на событие: цепочка middleware и обработчик.
type subscription struct {
	middleware []MiddlewareFunc
	handler    eventHandler
}

// Внутренний обработчик события с payload.
type eventHandler func(ctx Context, payload any) error

// NextFunc Продолжение цепочки middleware с контекстом события.
// Если передан nil, используется контекст текущего звена.
type NextFunc func(ctx Context) error

// MiddlewareFunc Общий middleware: обрабатывает контекст события и передаёт
// управление следующему звену вызовом next с исходным или производным
// контекстом (см. WithContext и WithValue). Если middleware не вызывает next,
// выполнение последующих middleware и обработчика прерывается. Един для
// событий Bot API и Client API.
type MiddlewareFunc func(ctx Context, next NextFunc) error

// Общее ядро диспетчера событий: подписки, middleware, цепочки вызовов.
// Безопасно для конкурентной регистрации и обработки.
type core struct {
	// cfg Конфигурация диспетчера.
	cfg configuration
	// mux Защита подписок.
	mux sync.RWMutex
	// globalMiddleware Общие middleware, оборачивающие каждый обработчик.
	globalMiddleware []MiddlewareFunc
	// events Подписки по событиям.
	events map[Event][]subscription
	// defaultHandler Обработчик необработанных обновлений.
	defaultHandler *subscription
}

// Handlers Диспетчер событий Update Bot API.
type Handlers struct {
	core
	// api Клиент Bot API.
	api *bot.API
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

	ret = &Handlers{api: api}
	ret.core.init()
	for _, cur = range opt {
		cur(&ret.cfg)
	}

	return
}

// Инициализация ядра диспетчера.
func (c *core) init() {
	c.events = make(map[Event][]subscription)
}

// Регистрация подписки на событие.
func (c *core) register(event Event, handler eventHandler, mw []MiddlewareFunc) {
	c.mux.Lock()
	c.events[event] = append(c.events[event], subscription{middleware: mw, handler: handler})
	c.mux.Unlock()
}

// Регистрация обработчика необработанных обновлений.
func (c *core) registerDefault(handler eventHandler, mw []MiddlewareFunc) {
	c.mux.Lock()
	c.defaultHandler = &subscription{middleware: mw, handler: handler}
	c.mux.Unlock()
}

// Use Регистрирует общие middleware, оборачивающие каждый обработчик события.
// Общие middleware выполняются до middleware конкретной подписки; если
// middleware не вызывает next, выполнение обработчика прерывается.
func (c *core) Use(mw ...MiddlewareFunc) {
	c.mux.Lock()
	c.globalMiddleware = append(c.globalMiddleware, mw...)
	c.mux.Unlock()
}

// Default Регистрирует обработчик необработанных обновлений: события без
// подписчиков и неизвестные типы. Payload — *types.Update.
func (h *Handlers) Default(fn func(ctx BotContext, update *types.Update) error, mw ...MiddlewareFunc) {
	h.registerDefault(func(ctx Context, payload any) error {
		return fn(ctx.(BotContext), payload.(*types.Update))
	}, mw)
}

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

// Обработка обновления с заданным контекстом.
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

// Передача ошибки обработчика ошибок или запись в stderr.
func (c *core) onError(ctx Context, err error) {
	if c.cfg.errorHandler != nil {
		c.cfg.errorHandler(ctx, err)
		return
	}
	log.Printf(tplHandlerError, ctx.ChatID(), err)
}

// Вызов цепочки подписок события: общие middleware, middleware
// подписки и обработчик. Ошибка обработчика передаётся в ErrorHandler и
// прерывает цепочку.
func (c *core) invoke(ctx Context, event Event, payload any) (handled bool) {
	var (
		subs []subscription
		sub  subscription
		n    int
		err  error
	)

	c.mux.RLock()
	subs = slices.Clone(c.events[event])
	c.mux.RUnlock()
	// Без подписчиков события цепочка не запускается: общие middleware
	// выполняются только для событий с обработчиками.
	if len(subs) == 0 {
		return
	}
	for n = range subs {
		sub = subs[n]
		if err = c.run(ctx, sub, payload); err != nil {
			c.onError(ctx, err)
			return
		}
		handled = true
	}

	return
}

// Выполнение подписки: общие middleware и middleware подписки вокруг обработчика.
func (c *core) run(ctx Context, sub subscription, payload any) (err error) {
	var (
		global  []MiddlewareFunc
		handler eventHandler
		n       int
	)

	c.mux.RLock()
	global = slices.Clone(c.globalMiddleware)
	c.mux.RUnlock()
	handler = sub.handler
	for n = len(sub.middleware) - 1; n >= 0; n-- {
		handler = wrapMiddleware(sub.middleware[n], handler)
	}
	for n = len(global) - 1; n >= 0; n-- {
		handler = wrapMiddleware(global[n], handler)
	}
	err = handler(ctx, payload)

	return
}

// Оборачивание обработчика одним middleware с передачей контекста по цепочке.
func wrapMiddleware(mw MiddlewareFunc, next eventHandler) (ret eventHandler) {
	ret = func(ctx Context, payload any) error {
		return mw(ctx, func(nextCtx Context) error {
			if nextCtx == nil {
				nextCtx = ctx
			}

			return next(nextCtx, payload)
		})
	}

	return
}

// Диспетчеризация обновления по событию и подтипам контента.
func (h *Handlers) dispatch(ctx BotContext, update *types.Update) {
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

// Вызов подписчиков подтипов контента сообщения; возвращает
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

// Вызов обработчика необработанных обновлений.
func (c *core) invokeDefault(ctx Context, update *types.Update) {
	var (
		sub *subscription
		err error
	)

	c.mux.RLock()
	sub = c.defaultHandler
	c.mux.RUnlock()
	if sub == nil {
		return
	}
	if err = c.run(ctx, *sub, update); err != nil {
		c.onError(ctx, err)
	}
}

// Вызов сквозного события пользователя для обновлений,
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
