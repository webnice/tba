package handlers

import (
	"github.com/webnice/tba/v11/types"
)

// События Update Bot API.
const (
	EventMessage                  Event = "message"
	EventEditedMessage            Event = "edited_message"
	EventChannelPost              Event = "channel_post"
	EventEditedChannelPost        Event = "edited_channel_post"
	EventBusinessConnection       Event = "business_connection"
	EventBusinessMessage          Event = "business_message"
	EventEditedBusinessMessage    Event = "edited_business_message"
	EventDeletedBusinessMessages  Event = "deleted_business_messages"
	EventGuestMessage             Event = "guest_message"
	EventMessageReaction          Event = "message_reaction"
	EventMessageReactionCount     Event = "message_reaction_count"
	EventInlineQuery              Event = "inline_query"
	EventChosenInlineResult       Event = "chosen_inline_result"
	EventCallbackQuery            Event = "callback_query"
	EventWidgetQuery              Event = "widget_query"
	EventSharedWidgetQuery        Event = "shared_widget_query"
	EventShippingQuery            Event = "shipping_query"
	EventPreCheckoutQuery         Event = "pre_checkout_query"
	EventPurchasedPaidMedia       Event = "purchased_paid_media"
	EventPoll                     Event = "poll"
	EventPollAnswer               Event = "poll_answer"
	EventMyChatMember             Event = "my_chat_member"
	EventChatMember               Event = "chat_member"
	EventChatJoinRequest          Event = "chat_join_request"
	EventChatBoost                Event = "chat_boost"
	EventRemovedChatBoost         Event = "removed_chat_boost"
	EventManagedBot               Event = "managed_bot"
	EventSubscription             Event = "subscription"
	EventStoppedMessageGeneration Event = "stopped_message_generation"
	EventTelegramUser             Event = "telegram_user"
	EventMessageText              Event = "message_text"
	EventMessagePhoto             Event = "message_photo"
	EventMessageAudio             Event = "message_audio"
	EventMessageDocument          Event = "message_document"
	EventMessageSticker           Event = "message_sticker"
	EventMessageVideo             Event = "message_video"
	EventMessageVideoNote         Event = "message_video_note"
	EventMessageVoice             Event = "message_voice"
	EventMessagePoll              Event = "message_poll"
	EventMessageLocation          Event = "message_location"
	EventMessageVenue             Event = "message_venue"
	EventMessageContact           Event = "message_contact"
	EventMessageDice              Event = "message_dice"
	EventMessageGame              Event = "message_game"
	EventMessageInvoice           Event = "message_invoice"
	EventMessageChecklist         Event = "message_checklist"
	EventMessageStory             Event = "message_story"
)

// Источник события обновления: payload из поля Update.
type eventSource struct {
	// event Событие источника.
	event Event
	// message Признак message-подобного события.
	message bool
	// payload Извлечение payload из обновления.
	payload func(update *types.Update) (payload any, found bool)
}

// Источник подтипа контента сообщения.
type subtypeSource struct {
	// event Событие подтипа.
	event Event
	// match Проверка подтипа сообщения.
	match func(message *types.Message) (ret bool)
}

// Источники событий в порядке полей Update.
//
//goland:noinspection DuplicatedCode
func updateEventSources() (ret []eventSource) {
	ret = []eventSource{
		{
			event:   EventMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.Message != nil {
					payload, found = update.Message, true
				}

				return
			},
		},
		{
			event:   EventEditedMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.EditedMessage != nil {
					payload, found = update.EditedMessage, true
				}

				return
			},
		},
		{
			event:   EventChannelPost,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.ChannelPost != nil {
					payload, found = update.ChannelPost, true
				}

				return
			},
		},
		{
			event:   EventEditedChannelPost,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.EditedChannelPost != nil {
					payload, found = update.EditedChannelPost, true
				}

				return
			},
		},
		{
			event: EventBusinessConnection,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.BusinessConnection != nil {
					payload, found = update.BusinessConnection, true
				}

				return
			},
		},
		{
			event:   EventBusinessMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.BusinessMessage != nil {
					payload, found = update.BusinessMessage, true
				}

				return
			},
		},
		{
			event:   EventEditedBusinessMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.EditedBusinessMessage != nil {
					payload, found = update.EditedBusinessMessage, true
				}

				return
			},
		},
		{
			event: EventDeletedBusinessMessages,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.DeletedBusinessMessages != nil {
					payload, found = update.DeletedBusinessMessages, true
				}

				return
			},
		},
		{
			event:   EventGuestMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.GuestMessage != nil {
					payload, found = update.GuestMessage, true
				}

				return
			},
		},
		{
			event: EventMessageReaction,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.MessageReaction != nil {
					payload, found = update.MessageReaction, true
				}

				return
			},
		},
		{
			event: EventMessageReactionCount,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.MessageReactionCount != nil {
					payload, found = update.MessageReactionCount, true
				}

				return
			},
		},
		{
			event: EventInlineQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.InlineQuery != nil {
					payload, found = update.InlineQuery, true
				}

				return
			},
		},
		{
			event: EventChosenInlineResult,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.ChosenInlineResult != nil {
					payload, found = update.ChosenInlineResult, true
				}

				return
			},
		},
		{
			event: EventCallbackQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.CallbackQuery != nil {
					payload, found = update.CallbackQuery, true
				}

				return
			},
		},
		{
			event: EventWidgetQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.WidgetQuery != nil {
					payload, found = update.WidgetQuery, true
				}

				return
			},
		},
		{
			event: EventSharedWidgetQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.SharedWidgetQuery != nil {
					payload, found = update.SharedWidgetQuery, true
				}

				return
			},
		},
		{
			event: EventShippingQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.ShippingQuery != nil {
					payload, found = update.ShippingQuery, true
				}

				return
			},
		},
		{
			event: EventPreCheckoutQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.PreCheckoutQuery != nil {
					payload, found = update.PreCheckoutQuery, true
				}

				return
			},
		},
		{
			event: EventPurchasedPaidMedia,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.PurchasedPaidMedia != nil {
					payload, found = update.PurchasedPaidMedia, true
				}

				return
			},
		},
		{
			event: EventPoll,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.Poll != nil {
					payload, found = update.Poll, true
				}

				return
			},
		},
		{
			event: EventPollAnswer,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.PollAnswer != nil {
					payload, found = update.PollAnswer, true
				}

				return
			},
		},
		{
			event: EventMyChatMember,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.MyChatMember != nil {
					payload, found = update.MyChatMember, true
				}

				return
			},
		},
		{
			event: EventChatMember,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.ChatMember != nil {
					payload, found = update.ChatMember, true
				}

				return
			},
		},
		{
			event: EventChatJoinRequest,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.ChatJoinRequest != nil {
					payload, found = update.ChatJoinRequest, true
				}

				return
			},
		},
		{
			event: EventChatBoost,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.ChatBoost != nil {
					payload, found = update.ChatBoost, true
				}

				return
			},
		},
		{
			event: EventRemovedChatBoost,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.RemovedChatBoost != nil {
					payload, found = update.RemovedChatBoost, true
				}

				return
			},
		},
		{
			event: EventManagedBot,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.ManagedBot != nil {
					payload, found = update.ManagedBot, true
				}

				return
			},
		},
		{
			event: EventSubscription,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.Subscription != nil {
					payload, found = update.Subscription, true
				}

				return
			},
		},
		{
			event: EventStoppedMessageGeneration,
			payload: func(update *types.Update) (payload any, found bool) {
				if update.StoppedMessageGeneration != nil {
					payload, found = update.StoppedMessageGeneration, true
				}

				return
			},
		},
	}

	return
}

// Подтипы контента сообщения.
//
//goland:noinspection DuplicatedCode
func subtypeSources() (ret []subtypeSource) {
	ret = []subtypeSource{
		{
			event: EventMessageText,
			match: func(message *types.Message) (ret bool) {
				ret = message.Text != ""

				return
			},
		},
		{
			event: EventMessagePhoto,
			match: func(message *types.Message) (ret bool) {
				ret = len(message.Photo) > 0

				return
			},
		},
		{
			event: EventMessageAudio,
			match: func(message *types.Message) (ret bool) {
				ret = message.Audio != nil

				return
			},
		},
		{
			event: EventMessageDocument,
			match: func(message *types.Message) (ret bool) {
				ret = message.Document != nil

				return
			},
		},
		{
			event: EventMessageSticker,
			match: func(message *types.Message) (ret bool) {
				ret = message.Sticker != nil

				return
			},
		},
		{
			event: EventMessageVideo,
			match: func(message *types.Message) (ret bool) {
				ret = message.Video != nil

				return
			},
		},
		{
			event: EventMessageVideoNote,
			match: func(message *types.Message) (ret bool) {
				ret = message.VideoNote != nil

				return
			},
		},
		{
			event: EventMessageVoice,
			match: func(message *types.Message) (ret bool) {
				ret = message.Voice != nil

				return
			},
		},
		{
			event: EventMessagePoll,
			match: func(message *types.Message) (ret bool) {
				ret = message.Poll != nil

				return
			},
		},
		{
			event: EventMessageLocation,
			match: func(message *types.Message) (ret bool) {
				ret = message.Location != nil

				return
			},
		},
		{
			event: EventMessageVenue,
			match: func(message *types.Message) (ret bool) {
				ret = message.Venue != nil

				return
			},
		},
		{
			event: EventMessageContact,
			match: func(message *types.Message) (ret bool) {
				ret = message.Contact != nil

				return
			},
		},
		{
			event: EventMessageDice,
			match: func(message *types.Message) (ret bool) {
				ret = message.Dice != nil

				return
			},
		},
		{
			event: EventMessageGame,
			match: func(message *types.Message) (ret bool) {
				ret = message.Game != nil

				return
			},
		},
		{
			event: EventMessageInvoice,
			match: func(message *types.Message) (ret bool) {
				ret = message.Invoice != nil

				return
			},
		},
		{
			event: EventMessageChecklist,
			match: func(message *types.Message) (ret bool) {
				ret = message.Checklist != nil

				return
			},
		},
		{
			event: EventMessageStory,
			match: func(message *types.Message) (ret bool) {
				ret = message.Story != nil

				return
			},
		},
	}

	return
}

// Message Регистрация обработчика события message; payload — *types.Message.
func (h *Handlers) Message(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessage, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// EditedMessage Регистрация обработчика события edited_message; payload — *types.Message.
func (h *Handlers) EditedMessage(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventEditedMessage, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// ChannelPost Регистрация обработчика события channel_post; payload — *types.Message.
func (h *Handlers) ChannelPost(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventChannelPost, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// EditedChannelPost Регистрация обработчика события edited_channel_post; payload — *types.Message.
func (h *Handlers) EditedChannelPost(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventEditedChannelPost, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// BusinessConnection Регистрация обработчика события business_connection; payload — *types.BusinessConnection.
func (h *Handlers) BusinessConnection(fn func(ctx BotContext, connection *types.BusinessConnection) error, mw ...MiddlewareFunc) {
	h.register(EventBusinessConnection, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.BusinessConnection)) }, mw)
}

// BusinessMessage Регистрация обработчика события business_message; payload — *types.Message.
func (h *Handlers) BusinessMessage(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventBusinessMessage, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// EditedBusinessMessage Регистрация обработчика события edited_business_message; payload — *types.Message.
func (h *Handlers) EditedBusinessMessage(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventEditedBusinessMessage, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// DeletedBusinessMessages Регистрация обработчика события deleted_business_messages; payload — *types.BusinessMessagesDeleted.
func (h *Handlers) DeletedBusinessMessages(fn func(ctx BotContext, deleted *types.BusinessMessagesDeleted) error, mw ...MiddlewareFunc) {
	h.register(EventDeletedBusinessMessages, func(ctx Context, payload any) error {
		return fn(ctx.(BotContext), payload.(*types.BusinessMessagesDeleted))
	}, mw)
}

// GuestMessage Регистрация обработчика события guest_message; payload — *types.Message.
func (h *Handlers) GuestMessage(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventGuestMessage, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageReaction Регистрация обработчика события message_reaction; payload — *types.MessageReactionUpdated.
func (h *Handlers) MessageReaction(fn func(ctx BotContext, reaction *types.MessageReactionUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventMessageReaction, func(ctx Context, payload any) error {
		return fn(ctx.(BotContext), payload.(*types.MessageReactionUpdated))
	}, mw)
}

// MessageReactionCount Регистрация обработчика события message_reaction_count; payload — *types.MessageReactionCountUpdated.
func (h *Handlers) MessageReactionCount(fn func(ctx BotContext, reaction *types.MessageReactionCountUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventMessageReactionCount, func(ctx Context, payload any) error {
		return fn(ctx.(BotContext), payload.(*types.MessageReactionCountUpdated))
	}, mw)
}

// InlineQuery Регистрация обработчика события inline_query; payload — *types.InlineQuery.
func (h *Handlers) InlineQuery(fn func(ctx BotContext, query *types.InlineQuery) error, mw ...MiddlewareFunc) {
	h.register(EventInlineQuery, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.InlineQuery)) }, mw)
}

// ChosenInlineResult Регистрация обработчика события chosen_inline_result; payload — *types.ChosenInlineResult.
func (h *Handlers) ChosenInlineResult(fn func(ctx BotContext, result *types.ChosenInlineResult) error, mw ...MiddlewareFunc) {
	h.register(EventChosenInlineResult, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.ChosenInlineResult)) }, mw)
}

// CallbackQuery Регистрация обработчика события callback_query; payload — *types.CallbackQuery.
func (h *Handlers) CallbackQuery(fn func(ctx BotContext, query *types.CallbackQuery) error, mw ...MiddlewareFunc) {
	h.register(EventCallbackQuery, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.CallbackQuery)) }, mw)
}

// WidgetQuery Регистрация обработчика события widget_query; payload — *types.WidgetQuery.
func (h *Handlers) WidgetQuery(fn func(ctx BotContext, query *types.WidgetQuery) error, mw ...MiddlewareFunc) {
	h.register(EventWidgetQuery, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.WidgetQuery)) }, mw)
}

// SharedWidgetQuery Регистрация обработчика события shared_widget_query; payload — *types.SharedWidgetQuery.
func (h *Handlers) SharedWidgetQuery(fn func(ctx BotContext, query *types.SharedWidgetQuery) error, mw ...MiddlewareFunc) {
	h.register(EventSharedWidgetQuery, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.SharedWidgetQuery)) }, mw)
}

// ShippingQuery Регистрация обработчика события shipping_query; payload — *types.ShippingQuery.
func (h *Handlers) ShippingQuery(fn func(ctx BotContext, query *types.ShippingQuery) error, mw ...MiddlewareFunc) {
	h.register(EventShippingQuery, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.ShippingQuery)) }, mw)
}

// PreCheckoutQuery Регистрация обработчика события pre_checkout_query; payload — *types.PreCheckoutQuery.
func (h *Handlers) PreCheckoutQuery(fn func(ctx BotContext, query *types.PreCheckoutQuery) error, mw ...MiddlewareFunc) {
	h.register(EventPreCheckoutQuery, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.PreCheckoutQuery)) }, mw)
}

// PurchasedPaidMedia Регистрация обработчика события purchased_paid_media; payload — *types.PaidMediaPurchased.
func (h *Handlers) PurchasedPaidMedia(fn func(ctx BotContext, purchased *types.PaidMediaPurchased) error, mw ...MiddlewareFunc) {
	h.register(EventPurchasedPaidMedia, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.PaidMediaPurchased)) }, mw)
}

// Poll Регистрация обработчика события poll; payload — *types.Poll.
func (h *Handlers) Poll(fn func(ctx BotContext, poll *types.Poll) error, mw ...MiddlewareFunc) {
	h.register(EventPoll, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Poll)) }, mw)
}

// PollAnswer Регистрация обработчика события poll_answer; payload — *types.PollAnswer.
func (h *Handlers) PollAnswer(fn func(ctx BotContext, answer *types.PollAnswer) error, mw ...MiddlewareFunc) {
	h.register(EventPollAnswer, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.PollAnswer)) }, mw)
}

// MyChatMember Регистрация обработчика события my_chat_member; payload — *types.ChatMemberUpdated.
func (h *Handlers) MyChatMember(fn func(ctx BotContext, updated *types.ChatMemberUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventMyChatMember, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.ChatMemberUpdated)) }, mw)
}

// ChatMember Регистрация обработчика события chat_member; payload — *types.ChatMemberUpdated.
func (h *Handlers) ChatMember(fn func(ctx BotContext, updated *types.ChatMemberUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventChatMember, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.ChatMemberUpdated)) }, mw)
}

// ChatJoinRequest Регистрация обработчика события chat_join_request; payload — *types.ChatJoinRequest.
func (h *Handlers) ChatJoinRequest(fn func(ctx BotContext, request *types.ChatJoinRequest) error, mw ...MiddlewareFunc) {
	h.register(EventChatJoinRequest, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.ChatJoinRequest)) }, mw)
}

// ChatBoost Регистрация обработчика события chat_boost; payload — *types.ChatBoostUpdated.
func (h *Handlers) ChatBoost(fn func(ctx BotContext, updated *types.ChatBoostUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventChatBoost, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.ChatBoostUpdated)) }, mw)
}

// RemovedChatBoost Регистрация обработчика события removed_chat_boost; payload — *types.ChatBoostRemoved.
func (h *Handlers) RemovedChatBoost(fn func(ctx BotContext, removed *types.ChatBoostRemoved) error, mw ...MiddlewareFunc) {
	h.register(EventRemovedChatBoost, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.ChatBoostRemoved)) }, mw)
}

// ManagedBot Регистрация обработчика события managed_bot; payload — *types.ManagedBotUpdated.
func (h *Handlers) ManagedBot(fn func(ctx BotContext, updated *types.ManagedBotUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventManagedBot, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.ManagedBotUpdated)) }, mw)
}

// Subscription Регистрация обработчика события subscription; payload — *types.BotSubscriptionUpdated.
func (h *Handlers) Subscription(fn func(ctx BotContext, updated *types.BotSubscriptionUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventSubscription, func(ctx Context, payload any) error {
		return fn(ctx.(BotContext), payload.(*types.BotSubscriptionUpdated))
	}, mw)
}

// StoppedMessageGeneration Регистрация обработчика события stopped_message_generation; payload — *types.MessageGenerationStopped.
func (h *Handlers) StoppedMessageGeneration(fn func(ctx BotContext, stopped *types.MessageGenerationStopped) error, mw ...MiddlewareFunc) {
	h.register(EventStoppedMessageGeneration, func(ctx Context, payload any) error {
		return fn(ctx.(BotContext), payload.(*types.MessageGenerationStopped))
	}, mw)
}

// TelegramUser Регистрация обработчика сквозного события telegram_user; payload — *types.User.
func (h *Handlers) TelegramUser(fn func(ctx BotContext, user *types.User) error, mw ...MiddlewareFunc) {
	h.register(EventTelegramUser, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.User)) }, mw)
}

// MessageText Регистрация обработчика подтипа контента message_text; payload — *types.Message.
func (h *Handlers) MessageText(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageText, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessagePhoto Регистрация обработчика подтипа контента message_photo; payload — *types.Message.
func (h *Handlers) MessagePhoto(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessagePhoto, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageAudio Регистрация обработчика подтипа контента message_audio; payload — *types.Message.
func (h *Handlers) MessageAudio(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageAudio, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageDocument Регистрация обработчика подтипа контента message_document; payload — *types.Message.
func (h *Handlers) MessageDocument(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageDocument, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageSticker Регистрация обработчика подтипа контента message_sticker; payload — *types.Message.
func (h *Handlers) MessageSticker(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageSticker, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageVideo Регистрация обработчика подтипа контента message_video; payload — *types.Message.
func (h *Handlers) MessageVideo(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVideo, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageVideoNote Регистрация обработчика подтипа контента message_video_note; payload — *types.Message.
func (h *Handlers) MessageVideoNote(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVideoNote, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageVoice Регистрация обработчика подтипа контента message_voice; payload — *types.Message.
func (h *Handlers) MessageVoice(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVoice, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessagePoll Регистрация обработчика подтипа контента message_poll; payload — *types.Message.
func (h *Handlers) MessagePoll(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessagePoll, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageLocation Регистрация обработчика подтипа контента message_location; payload — *types.Message.
func (h *Handlers) MessageLocation(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageLocation, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageVenue Регистрация обработчика подтипа контента message_venue; payload — *types.Message.
func (h *Handlers) MessageVenue(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVenue, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageContact Регистрация обработчика подтипа контента message_contact; payload — *types.Message.
func (h *Handlers) MessageContact(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageContact, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageDice Регистрация обработчика подтипа контента message_dice; payload — *types.Message.
func (h *Handlers) MessageDice(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageDice, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageGame Регистрация обработчика подтипа контента message_game; payload — *types.Message.
func (h *Handlers) MessageGame(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageGame, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageInvoice Регистрация обработчика подтипа контента message_invoice; payload — *types.Message.
func (h *Handlers) MessageInvoice(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageInvoice, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageChecklist Регистрация обработчика подтипа контента message_checklist; payload — *types.Message.
func (h *Handlers) MessageChecklist(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageChecklist, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}

// MessageStory Регистрация обработчика подтипа контента message_story; payload — *types.Message.
func (h *Handlers) MessageStory(fn func(ctx BotContext, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageStory, func(ctx Context, payload any) error { return fn(ctx.(BotContext), payload.(*types.Message)) }, mw)
}
