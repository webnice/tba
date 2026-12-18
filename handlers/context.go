package handlers

import (
	"context"
	"time"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

// Context Общий контекст события: контекст обновления и базовые шорткаты
// доступа к содержимому. Един для событий Bot API и Client API; middleware
// работают с общим контекстом.
type Context interface {
	context.Context
	// Text Текст сообщения события.
	Text() string
	// ChatID Идентификатор чата события; 0 — событие не привязано к чату.
	ChatID() int64
	// SenderID Идентификатор пользователя — инициатора события; 0 — объект
	// пользователя отсутствует.
	SenderID() int64
}

// BotContext Контекст события Bot API: общий контекст, обновление Telegram,
// связанный handle клиента Bot API и шорткаты доступа к содержимому.
type BotContext interface {
	Context
	// Update Обновление Telegram.
	Update() *types.Update
	// API Handle клиента Bot API с контекстом обновления.
	API() *bot.API
	// Chat Чат события; nil, если событие не привязано к чату.
	Chat() *types.Chat
	// Sender Пользователь — инициатор события.
	Sender() *types.User
}

// WithContext Возвращает копию контекста события с новым фоновым контекстом.
// Связанный handle клиента (BotContext.API или ClientContext.API) также
// наследует stdCtx. Если stdCtx равен nil, используется контекст ctx.
func WithContext(ctx Context, stdCtx context.Context) (ret Context) {
	if stdCtx == nil {
		stdCtx = ctx
	}
	switch c := ctx.(type) {
	case *eventContext:
		cp := *c
		cp.Context = stdCtx
		cp.api = c.api.WithContext(stdCtx)
		ret = &cp
	case *clientEventContext:
		cp := *c
		cp.Context = stdCtx
		cp.cli = c.cli.WithContext(stdCtx)
		ret = &cp
	default:
		ret = &valueContext{Context: ctx, stdCtx: stdCtx}
	}

	return
}

// WithValue Возвращает копию контекста события со значением, ассоциированным
// с ключом. Предназначена для передачи данных из middleware обработчикам.
func WithValue(ctx Context, key, val any) (ret Context) {
	ret = WithContext(ctx, context.WithValue(ctx, key, val))

	return
}

// Обёртка пользовательской реализации Context с заменённым фоновым контекстом.
type valueContext struct {
	Context
	stdCtx context.Context
}

// Deadline Дедлайн фонового контекста.
func (c *valueContext) Deadline() (ret time.Time, ok bool) { return c.stdCtx.Deadline() }

// Done Канал отмены фонового контекста.
func (c *valueContext) Done() (ret <-chan struct{}) { return c.stdCtx.Done() }

// Err Ошибка отмены фонового контекста.
func (c *valueContext) Err() (ret error) { return c.stdCtx.Err() }

// Value Значение из фонового контекста.
func (c *valueContext) Value(key any) (ret any) { return c.stdCtx.Value(key) }

// Реализация контекста события Bot API.
type eventContext struct {
	// Контекст обновления: фон опроса или HTTP-запрос webhook.
	context.Context
	// update Обновление Telegram.
	update *types.Update
	// api Handle клиента с контекстом обновления.
	api *bot.API
}

// Update Обновление Telegram.
func (c *eventContext) Update() *types.Update { return c.update }

// API Handle клиента Bot API с контекстом обновления: вызовы методов
// наследуют отмену и дедлайн обработки обновления.
func (c *eventContext) API() *bot.API { return c.api }

// Text Текст сообщения события; пустая строка, если событие не несёт текст.
func (c *eventContext) Text() (ret string) {
	var (
		msg *types.Message
	)

	if msg = c.message(); msg != nil {
		ret = msg.Text
	}

	return
}

// ChatID Идентификатор чата события; 0, если событие не привязано к чату.
func (c *eventContext) ChatID() (ret int64) {
	var (
		msg *types.Message
	)

	if msg = c.message(); msg != nil {
		ret = msg.Chat.ID
	}

	return
}

// SenderID Идентификатор пользователя — инициатора события.
func (c *eventContext) SenderID() (ret int64) {
	var (
		user *types.User
	)

	if user = c.Sender(); user != nil {
		ret = user.ID
	}

	return
}

// Chat Чат события; nil, если событие не привязано к чату.
func (c *eventContext) Chat() (ret *types.Chat) {
	var (
		msg *types.Message
	)

	if msg = c.message(); msg != nil {
		ret = &msg.Chat
	}

	return
}

// Sender Пользователь — инициатор события; nil, если событие не несёт User.
func (c *eventContext) Sender() (ret *types.User) {
	ret = userOf(c.update)

	return
}

// Сообщение события: первое заполненное из message-подобных полей.
func (c *eventContext) message() (ret *types.Message) {
	var (
		upd = c.update
	)

	switch {
	case upd.Message != nil:
		ret = upd.Message
	case upd.EditedMessage != nil:
		ret = upd.EditedMessage
	case upd.ChannelPost != nil:
		ret = upd.ChannelPost
	case upd.EditedChannelPost != nil:
		ret = upd.EditedChannelPost
	case upd.BusinessMessage != nil:
		ret = upd.BusinessMessage
	case upd.EditedBusinessMessage != nil:
		ret = upd.EditedBusinessMessage
	case upd.GuestMessage != nil:
		ret = upd.GuestMessage
	}

	return
}

// Пользователь — инициатор обновления: первый найденный объект User.
func userOf(update *types.Update) (ret *types.User) {
	var (
		msg *types.Message
	)

	switch {
	case update.Message != nil && update.Message.From != nil:
		ret = update.Message.From
	case update.EditedMessage != nil && update.EditedMessage.From != nil:
		ret = update.EditedMessage.From
	case update.ChannelPost != nil && update.ChannelPost.From != nil:
		ret = update.ChannelPost.From
	case update.EditedChannelPost != nil && update.EditedChannelPost.From != nil:
		ret = update.EditedChannelPost.From
	case update.BusinessMessage != nil && update.BusinessMessage.From != nil:
		ret = update.BusinessMessage.From
	case update.EditedBusinessMessage != nil && update.EditedBusinessMessage.From != nil:
		ret = update.EditedBusinessMessage.From
	case update.GuestMessage != nil && update.GuestMessage.From != nil:
		ret = update.GuestMessage.From
	case update.InlineQuery != nil:
		ret = &update.InlineQuery.From
	case update.ChosenInlineResult != nil:
		ret = &update.ChosenInlineResult.From
	case update.CallbackQuery != nil:
		ret = &update.CallbackQuery.From
	case update.WidgetQuery != nil:
		ret = &update.WidgetQuery.From
	case update.SharedWidgetQuery != nil:
		ret = &update.SharedWidgetQuery.From
	case update.ShippingQuery != nil:
		ret = &update.ShippingQuery.From
	case update.PreCheckoutQuery != nil:
		ret = &update.PreCheckoutQuery.From
	case update.PurchasedPaidMedia != nil:
		ret = &update.PurchasedPaidMedia.From
	case update.PollAnswer != nil && update.PollAnswer.User != nil:
		ret = update.PollAnswer.User
	case update.ChatJoinRequest != nil:
		ret = &update.ChatJoinRequest.From
	case update.MyChatMember != nil:
		ret = &update.MyChatMember.From
	case update.ChatMember != nil:
		ret = &update.ChatMember.From
	}
	// Пользователь внутри сообщения обратного вызова.
	if ret == nil {
		if msg = (&eventContext{update: update}).message(); msg != nil && msg.From != nil {
			ret = msg.From
		}
	}

	return
}

// Идентификатор чата обновления для упорядочивания обработки;
// 0 — обновление без чата.
func chatIDOf(update *types.Update) (ret int64) {
	var (
		msg *types.Message
	)

	if msg = (&eventContext{update: update}).message(); msg != nil {
		return msg.Chat.ID
	}
	switch {
	case update.CallbackQuery != nil:
		switch m := update.CallbackQuery.Message.(type) {
		case types.Message:
			return m.Chat.ID
		case types.InaccessibleMessage:
			return m.Chat.ID
		}
	case update.MessageReaction != nil:
		return update.MessageReaction.Chat.ID
	case update.MessageReactionCount != nil:
		return update.MessageReactionCount.Chat.ID
	case update.ChatBoost != nil:
		return update.ChatBoost.Chat.ID
	case update.RemovedChatBoost != nil:
		return update.RemovedChatBoost.Chat.ID
	case update.MyChatMember != nil:
		return update.MyChatMember.Chat.ID
	case update.ChatMember != nil:
		return update.ChatMember.Chat.ID
	}

	return
}
