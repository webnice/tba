package handlers

import (
	"context"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

// Context Контекст события: контекст обновления, доступ к обновлению,
// связанному handle клиента Bot API и шорткаты доступа к содержимому.
type Context interface {
	context.Context
	// Update Обновление Telegram.
	Update() *types.Update
	// API Handle клиента Bot API с контекстом обновления.
	API() *bot.API
	// Text Текст сообщения события.
	Text() string
	// Chat Чат события; nil, если событие не привязано к чату.
	Chat() *types.Chat
	// Sender Пользователь — инициатор события.
	Sender() *types.User
}

// eventContext Реализация контекста события.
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

// message Сообщение события: первое заполненное из message-подобных полей.
func (c *eventContext) message() (ret *types.Message) {
	var (
		upd = c.update
	)

	switch {
	case !isZeroValue(upd.Message):
		ret = &upd.Message
	case !isZeroValue(upd.EditedMessage):
		ret = &upd.EditedMessage
	case !isZeroValue(upd.ChannelPost):
		ret = &upd.ChannelPost
	case !isZeroValue(upd.EditedChannelPost):
		ret = &upd.EditedChannelPost
	case !isZeroValue(upd.BusinessMessage):
		ret = &upd.BusinessMessage
	case !isZeroValue(upd.EditedBusinessMessage):
		ret = &upd.EditedBusinessMessage
	case !isZeroValue(upd.GuestMessage):
		ret = &upd.GuestMessage
	}

	return
}

// userOf Пользователь — инициатор обновления: первый найденный объект User.
func userOf(update *types.Update) (ret *types.User) {
	var (
		msg *types.Message
	)

	switch {
	case !isZeroValue(update.Message.From):
		ret = &update.Message.From
	case !isZeroValue(update.EditedMessage.From):
		ret = &update.EditedMessage.From
	case !isZeroValue(update.ChannelPost.From):
		ret = &update.ChannelPost.From
	case !isZeroValue(update.EditedChannelPost.From):
		ret = &update.EditedChannelPost.From
	case !isZeroValue(update.BusinessMessage.From):
		ret = &update.BusinessMessage.From
	case !isZeroValue(update.EditedBusinessMessage.From):
		ret = &update.EditedBusinessMessage.From
	case !isZeroValue(update.GuestMessage.From):
		ret = &update.GuestMessage.From
	case !isZeroValue(update.InlineQuery.From):
		ret = &update.InlineQuery.From
	case !isZeroValue(update.ChosenInlineResult.From):
		ret = &update.ChosenInlineResult.From
	case !isZeroValue(update.CallbackQuery.From):
		ret = &update.CallbackQuery.From
	case !isZeroValue(update.WidgetQuery.From):
		ret = &update.WidgetQuery.From
	case !isZeroValue(update.SharedWidgetQuery.From):
		ret = &update.SharedWidgetQuery.From
	case !isZeroValue(update.ShippingQuery.From):
		ret = &update.ShippingQuery.From
	case !isZeroValue(update.PreCheckoutQuery.From):
		ret = &update.PreCheckoutQuery.From
	case !isZeroValue(update.PurchasedPaidMedia.From):
		ret = &update.PurchasedPaidMedia.From
	case !isZeroValue(update.PollAnswer.User):
		ret = &update.PollAnswer.User
	case !isZeroValue(update.ChatJoinRequest.From):
		ret = &update.ChatJoinRequest.From
	case !isZeroValue(update.MyChatMember.From):
		ret = &update.MyChatMember.From
	case !isZeroValue(update.ChatMember.From):
		ret = &update.ChatMember.From
	}
	// Пользователь внутри сообщения обратного вызова.
	if ret == nil {
		if msg = (&eventContext{update: update}).message(); msg != nil && !isZeroValue(msg.From) {
			ret = &msg.From
		}
	}

	return
}

// chatIDOf Идентификатор чата обновления для упорядочивания обработки;
// 0 — обновление без чата.
func chatIDOf(update *types.Update) (ret int64) {
	var (
		msg *types.Message
	)

	if msg = (&eventContext{update: update}).message(); msg != nil {
		return msg.Chat.ID
	}
	switch {
	case !isZeroValue(update.CallbackQuery):
		switch m := update.CallbackQuery.Message.(type) {
		case types.Message:
			return m.Chat.ID
		case types.InaccessibleMessage:
			return m.Chat.ID
		}
	case !isZeroValue(update.MessageReaction):
		return update.MessageReaction.Chat.ID
	case !isZeroValue(update.MessageReactionCount):
		return update.MessageReactionCount.Chat.ID
	case !isZeroValue(update.ChatBoost):
		return update.ChatBoost.Chat.ID
	case !isZeroValue(update.RemovedChatBoost):
		return update.RemovedChatBoost.Chat.ID
	case !isZeroValue(update.MyChatMember):
		return update.MyChatMember.Chat.ID
	case !isZeroValue(update.ChatMember):
		return update.ChatMember.Chat.ID
	}

	return
}
