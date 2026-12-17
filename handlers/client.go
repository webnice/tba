package handlers

import (
	"context"
	"fmt"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/updates"
	"github.com/gotd/td/tg"

	"github.com/webnice/tba/v11/client"
)

// ClientContext Контекст события Client API: общий контекст, сырое
// обновление, связанный клиент и шорткаты доступа к содержимому.
type ClientContext interface {
	Context
	// Raw Сырое обновление Client API.
	Raw() tg.UpdateClass
	// API Клиент Client API с контекстом обновления.
	API() *client.API
	// Message Сообщение события; nil, если событие не несёт сообщение.
	Message() *tg.Message
	// Sender Пользователь — инициатор события; nil, если объект User
	// отсутствует в сущностях контейнера обновления.
	Sender() *tg.User
}

// clientEventContext Реализация контекста события Client API.
type clientEventContext struct {
	// Контекст обновления: фон процесса Run.
	context.Context
	// update Сырое обновление.
	update tg.UpdateClass
	// message Сообщение события.
	message *tg.Message
	// users Пользователи контейнера обновления по идентификаторам.
	users map[int64]*tg.User
	// cli Клиент Client API.
	cli *client.API
}

// Client Диспетчер событий Client API поверх клиента gotd: та же модель
// регистрации обработчиков и middleware, что и для Bot API. Получение
// событий — через менеджер обновлений gotd с восстановлением пропусков
// (gap recovery).
type Client struct {
	core
	// cli Клиент Client API.
	cli *client.API
	// mgr Менеджер обновлений gotd.
	mgr *updates.Manager
}

// NewClient Создаёт диспетчер событий поверх клиента Client API и регистрирует
// его менеджер обновлений обработчиком входящих обновлений клиента. Приём
// обновлений запускается методом Run внутри процесса Run клиента.
func NewClient(cli *client.API, opt ...Option) (ret *Client) {
	var (
		cur Option
	)

	ret = &Client{cli: cli}
	ret.core.init()
	ret.mgr = updates.New(updates.Config{Handler: telegram.UpdateHandlerFunc(func(ctx context.Context, u tg.UpdatesClass) error {
		return ret.Handle(ctx, u)
	})})
	cli.SetUpdateHandler(ret.mgr)
	for _, cur = range opt {
		cur(&ret.cfg)
	}

	return
}

// Raw Обновление Client API.
func (c *clientEventContext) Raw() tg.UpdateClass { return c.update }

// API Клиент Client API с контекстом обновления: вызовы методов
// наследуют отмену и дедлайн обработки обновления.
func (c *clientEventContext) API() *client.API { return c.cli }

// Message Сообщение события; nil, если событие не несёт сообщение.
func (c *clientEventContext) Message() *tg.Message { return c.message }

// Text Текст сообщения события; пустая строка, если событие не несёт текст.
func (c *clientEventContext) Text() (ret string) {
	if c.message != nil {
		ret = c.message.Message
	}

	return
}

// ChatID Идентификатор чата события; 0, если событие не привязано к чату.
func (c *clientEventContext) ChatID() (ret int64) {
	if c.message == nil {
		return
	}
	ret = peerID(c.message.PeerID)

	return
}

// SenderID Идентификатор пользователя — инициатора события.
func (c *clientEventContext) SenderID() (ret int64) {
	var (
		user *tg.User
	)

	if user = c.Sender(); user != nil {
		ret = user.ID
	}

	return
}

// Sender Пользователь — инициатор события; nil, если объект User отсутствует
// в сущностях контейнера обновления.
func (c *clientEventContext) Sender() (ret *tg.User) {
	switch u := c.update.(type) {
	case *tg.UpdateNewMessage, *tg.UpdateEditMessage:
		if c.message == nil {
			return
		}
		if peer, ok := c.message.FromID.(*tg.PeerUser); ok {
			ret = c.users[peer.UserID]
		}
	case *tg.UpdateBotInlineQuery:
		ret = c.users[u.UserID]
	case *tg.UpdateBotInlineSend:
		ret = c.users[u.UserID]
	case *tg.UpdateBotCallbackQuery:
		ret = c.users[u.UserID]
	case *tg.UpdateMessagePollVote:
		if peer, isPeer := u.Peer.(*tg.PeerUser); isPeer {
			ret = c.users[peer.UserID]
		}
	case *tg.UpdateBotShippingQuery:
		ret = c.users[u.UserID]
	case *tg.UpdateBotPrecheckoutQuery:
		ret = c.users[u.UserID]
	}

	return
}

// Run Запускает приём и диспетчеризацию обновлений клиента; метод выполняется
// внутри процесса Run клиента и завершается вместе с ним.
func (h *Client) Run(ctx context.Context) (err error) {
	var (
		raw   *telegram.Client
		id    int64
		isBot bool
		ok    bool
	)

	if raw = h.cli.Raw(); raw == nil {
		err = catalog.Runtime.Bind("Run")

		return
	}
	if id, isBot, ok = raw.SelfID(); !ok {
		err = catalog.NotAuthorized.Anchor()

		return
	}
	err = h.mgr.Run(ctx, h.cli.API(), id, updates.AuthOptions{IsBot: isBot})

	return
}

// Handle Приём контейнера обновлений gotd; реализация интерфейса
// telegram.UpdateHandler. Точка входа для приёма обновлений вручную.
func (h *Client) Handle(ctx context.Context, u tg.UpdatesClass) (err error) {
	h.dispatchUpdates(ctx, u)

	return
}

// dispatchUpdates Разбор контейнера обновлений и диспетчеризация событий.
func (h *Client) dispatchUpdates(ctx context.Context, u tg.UpdatesClass) {
	var (
		items []tg.UpdateClass
		users map[int64]*tg.User
		n     int
	)

	items, users = splitUpdates(u)
	// Panic recovery: падение обработчика не роняет процесс получения обновлений.
	defer func() {
		if rec := recover(); rec != nil {
			h.onError(&clientEventContext{Context: ctx, cli: h.cli}, fmt.Errorf("panic: %v", rec))
		}
	}()
	for n = range items {
		h.dispatch(ctx, items[n], users)
	}
}

// dispatch Диспетчеризация одного обновления по событию и подтипам контента.
func (h *Client) dispatch(ctx context.Context, update tg.UpdateClass, users map[int64]*tg.User) {
	var (
		ectx = &clientEventContext{Context: ctx, update: update, users: users, cli: h.cli.WithContext(ctx)}
		msg  *tg.Message
		ok   bool
	)

	// Message-подобные события: извлечение сообщения и событийные подтипы.
	if msg, ok = messageOf(update); ok {
		ectx.message = msg
		if h.invokeSubtypes(ectx, msg) {
			return
		}
		if h.invoke(ectx, eventOfUpdate(update), msg) {
			return
		}
		h.invokeDefault(ectx, update)
		return
	}
	// События с типизированной нагрузкой.
	if h.invokeTyped(ectx, update) {
		h.invokeClientUser(ectx)
		return
	}
	// Неизвестный тип обновления.
	h.invokeClientUser(ectx)
	h.invokeDefault(ectx, update)
}

// invokeClientUser Вызов сквозного события пользователя для обновлений,
// несущих объект User.
func (h *Client) invokeClientUser(ctx *clientEventContext) {
	if ctx.Sender() == nil {
		return
	}
	h.invoke(ctx, EventTelegramUser, ctx.Sender())
}

// invokeDefault Вызов обработчика необработанных обновлений.
func (h *Client) invokeDefault(ctx Context, update tg.UpdateClass) {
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

// Default Регистрирует обработчик необработанных обновлений: события без
// подписчиков и неизвестные типы. Payload — tg.UpdateClass.
func (h *Client) Default(fn func(ctx ClientContext, update tg.UpdateClass) error, mw ...MiddlewareFunc) {
	h.registerDefault(func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(tg.UpdateClass))
	}, mw)
}

// RawUpdate Регистрирует обработчик всех необработанных обновлений без
// типизации; вызывается после событийных обработчиков.
func (h *Client) RawUpdate(fn func(ctx ClientContext, update tg.UpdateClass) error, mw ...MiddlewareFunc) {
	h.register(clientEventRaw, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(tg.UpdateClass))
	}, mw)
}

// clientEventRaw Событие необработанных обновлений.
const clientEventRaw Event = "client_raw_update"
