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

// eventSource Источник события обновления: payload из поля Update.
type eventSource struct {
	// event Событие источника.
	event Event
	// message Признак message-подобного события.
	message bool
	// payload Извлечение payload из обновления.
	payload func(update *types.Update) (payload any, found bool)
}

// subtypeSource Источник подтипа контента сообщения.
type subtypeSource struct {
	// event Событие подтипа.
	event Event
	// match Проверка подтипа сообщения.
	match func(message *types.Message) (ret bool)
}

// updateEventSources Источники событий в порядке полей Update.
//
//goland:noinspection DuplicatedCode
func updateEventSources() (ret []eventSource) {
	ret = []eventSource{
		{
			event:   EventMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.Message) {
					payload, found = &update.Message, true
				}

				return
			},
		},
		{
			event:   EventEditedMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.EditedMessage) {
					payload, found = &update.EditedMessage, true
				}

				return
			},
		},
		{
			event:   EventChannelPost,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.ChannelPost) {
					payload, found = &update.ChannelPost, true
				}

				return
			},
		},
		{
			event:   EventEditedChannelPost,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.EditedChannelPost) {
					payload, found = &update.EditedChannelPost, true
				}

				return
			},
		},
		{
			event: EventBusinessConnection,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.BusinessConnection) {
					payload, found = &update.BusinessConnection, true
				}

				return
			},
		},
		{
			event:   EventBusinessMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.BusinessMessage) {
					payload, found = &update.BusinessMessage, true
				}

				return
			},
		},
		{
			event:   EventEditedBusinessMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.EditedBusinessMessage) {
					payload, found = &update.EditedBusinessMessage, true
				}

				return
			},
		},
		{
			event: EventDeletedBusinessMessages,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.DeletedBusinessMessages) {
					payload, found = &update.DeletedBusinessMessages, true
				}

				return
			},
		},
		{
			event:   EventGuestMessage,
			message: true,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.GuestMessage) {
					payload, found = &update.GuestMessage, true
				}

				return
			},
		},
		{
			event: EventMessageReaction,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.MessageReaction) {
					payload, found = &update.MessageReaction, true
				}

				return
			},
		},
		{
			event: EventMessageReactionCount,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.MessageReactionCount) {
					payload, found = &update.MessageReactionCount, true
				}

				return
			},
		},
		{
			event: EventInlineQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.InlineQuery) {
					payload, found = &update.InlineQuery, true
				}

				return
			},
		},
		{
			event: EventChosenInlineResult,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.ChosenInlineResult) {
					payload, found = &update.ChosenInlineResult, true
				}

				return
			},
		},
		{
			event: EventCallbackQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.CallbackQuery) {
					payload, found = &update.CallbackQuery, true
				}

				return
			},
		},
		{
			event: EventWidgetQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.WidgetQuery) {
					payload, found = &update.WidgetQuery, true
				}

				return
			},
		},
		{
			event: EventSharedWidgetQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.SharedWidgetQuery) {
					payload, found = &update.SharedWidgetQuery, true
				}

				return
			},
		},
		{
			event: EventShippingQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.ShippingQuery) {
					payload, found = &update.ShippingQuery, true
				}

				return
			},
		},
		{
			event: EventPreCheckoutQuery,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.PreCheckoutQuery) {
					payload, found = &update.PreCheckoutQuery, true
				}

				return
			},
		},
		{
			event: EventPurchasedPaidMedia,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.PurchasedPaidMedia) {
					payload, found = &update.PurchasedPaidMedia, true
				}

				return
			},
		},
		{
			event: EventPoll,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.Poll) {
					payload, found = &update.Poll, true
				}

				return
			},
		},
		{
			event: EventPollAnswer,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.PollAnswer) {
					payload, found = &update.PollAnswer, true
				}

				return
			},
		},
		{
			event: EventMyChatMember,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.MyChatMember) {
					payload, found = &update.MyChatMember, true
				}

				return
			},
		},
		{
			event: EventChatMember,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.ChatMember) {
					payload, found = &update.ChatMember, true
				}

				return
			},
		},
		{
			event: EventChatJoinRequest,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.ChatJoinRequest) {
					payload, found = &update.ChatJoinRequest, true
				}

				return
			},
		},
		{
			event: EventChatBoost,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.ChatBoost) {
					payload, found = &update.ChatBoost, true
				}

				return
			},
		},
		{
			event: EventRemovedChatBoost,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.RemovedChatBoost) {
					payload, found = &update.RemovedChatBoost, true
				}

				return
			},
		},
		{
			event: EventManagedBot,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.ManagedBot) {
					payload, found = &update.ManagedBot, true
				}

				return
			},
		},
		{
			event: EventSubscription,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.Subscription) {
					payload, found = &update.Subscription, true
				}

				return
			},
		},
		{
			event: EventStoppedMessageGeneration,
			payload: func(update *types.Update) (payload any, found bool) {
				if !isZeroValue(update.StoppedMessageGeneration) {
					payload, found = &update.StoppedMessageGeneration, true
				}

				return
			},
		},
	}

	return
}

// subtypeSources Подтипы контента сообщения.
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
				ret = !isZeroValue(message.Audio)

				return
			},
		},
		{
			event: EventMessageDocument,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Document)

				return
			},
		},
		{
			event: EventMessageSticker,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Sticker)

				return
			},
		},
		{
			event: EventMessageVideo,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Video)

				return
			},
		},
		{
			event: EventMessageVideoNote,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.VideoNote)

				return
			},
		},
		{
			event: EventMessageVoice,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Voice)

				return
			},
		},
		{
			event: EventMessagePoll,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Poll)

				return
			},
		},
		{
			event: EventMessageLocation,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Location)

				return
			},
		},
		{
			event: EventMessageVenue,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Venue)

				return
			},
		},
		{
			event: EventMessageContact,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Contact)

				return
			},
		},
		{
			event: EventMessageDice,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Dice)

				return
			},
		},
		{
			event: EventMessageGame,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Game)

				return
			},
		},
		{
			event: EventMessageInvoice,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Invoice)

				return
			},
		},
		{
			event: EventMessageChecklist,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Checklist)

				return
			},
		},
		{
			event: EventMessageStory,
			match: func(message *types.Message) (ret bool) {
				ret = !isZeroValue(message.Story)

				return
			},
		},
	}

	return
}

// Message Регистрация обработчика события message; payload — *types.Message.
func (h *Handlers) Message(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessage, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// EditedMessage Регистрация обработчика события edited_message; payload — *types.Message.
func (h *Handlers) EditedMessage(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventEditedMessage, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// ChannelPost Регистрация обработчика события channel_post; payload — *types.Message.
func (h *Handlers) ChannelPost(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventChannelPost, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// EditedChannelPost Регистрация обработчика события edited_channel_post; payload — *types.Message.
func (h *Handlers) EditedChannelPost(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventEditedChannelPost, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// BusinessConnection Регистрация обработчика события business_connection; payload — *types.BusinessConnection.
func (h *Handlers) BusinessConnection(fn func(ctx Context, connection *types.BusinessConnection) error, mw ...MiddlewareFunc) {
	h.register(EventBusinessConnection, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.BusinessConnection)) }, mw)
}

// BusinessMessage Регистрация обработчика события business_message; payload — *types.Message.
func (h *Handlers) BusinessMessage(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventBusinessMessage, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// EditedBusinessMessage Регистрация обработчика события edited_business_message; payload — *types.Message.
func (h *Handlers) EditedBusinessMessage(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventEditedBusinessMessage, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// DeletedBusinessMessages Регистрация обработчика события deleted_business_messages; payload — *types.BusinessMessagesDeleted.
func (h *Handlers) DeletedBusinessMessages(fn func(ctx Context, deleted *types.BusinessMessagesDeleted) error, mw ...MiddlewareFunc) {
	h.register(EventDeletedBusinessMessages, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.BusinessMessagesDeleted)) }, mw)
}

// GuestMessage Регистрация обработчика события guest_message; payload — *types.Message.
func (h *Handlers) GuestMessage(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventGuestMessage, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageReaction Регистрация обработчика события message_reaction; payload — *types.MessageReactionUpdated.
func (h *Handlers) MessageReaction(fn func(ctx Context, reaction *types.MessageReactionUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventMessageReaction, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.MessageReactionUpdated)) }, mw)
}

// MessageReactionCount Регистрация обработчика события message_reaction_count; payload — *types.MessageReactionCountUpdated.
func (h *Handlers) MessageReactionCount(fn func(ctx Context, reaction *types.MessageReactionCountUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventMessageReactionCount, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.MessageReactionCountUpdated)) }, mw)
}

// InlineQuery Регистрация обработчика события inline_query; payload — *types.InlineQuery.
func (h *Handlers) InlineQuery(fn func(ctx Context, query *types.InlineQuery) error, mw ...MiddlewareFunc) {
	h.register(EventInlineQuery, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.InlineQuery)) }, mw)
}

// ChosenInlineResult Регистрация обработчика события chosen_inline_result; payload — *types.ChosenInlineResult.
func (h *Handlers) ChosenInlineResult(fn func(ctx Context, result *types.ChosenInlineResult) error, mw ...MiddlewareFunc) {
	h.register(EventChosenInlineResult, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.ChosenInlineResult)) }, mw)
}

// CallbackQuery Регистрация обработчика события callback_query; payload — *types.CallbackQuery.
func (h *Handlers) CallbackQuery(fn func(ctx Context, query *types.CallbackQuery) error, mw ...MiddlewareFunc) {
	h.register(EventCallbackQuery, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.CallbackQuery)) }, mw)
}

// WidgetQuery Регистрация обработчика события widget_query; payload — *types.WidgetQuery.
func (h *Handlers) WidgetQuery(fn func(ctx Context, query *types.WidgetQuery) error, mw ...MiddlewareFunc) {
	h.register(EventWidgetQuery, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.WidgetQuery)) }, mw)
}

// SharedWidgetQuery Регистрация обработчика события shared_widget_query; payload — *types.SharedWidgetQuery.
func (h *Handlers) SharedWidgetQuery(fn func(ctx Context, query *types.SharedWidgetQuery) error, mw ...MiddlewareFunc) {
	h.register(EventSharedWidgetQuery, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.SharedWidgetQuery)) }, mw)
}

// ShippingQuery Регистрация обработчика события shipping_query; payload — *types.ShippingQuery.
func (h *Handlers) ShippingQuery(fn func(ctx Context, query *types.ShippingQuery) error, mw ...MiddlewareFunc) {
	h.register(EventShippingQuery, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.ShippingQuery)) }, mw)
}

// PreCheckoutQuery Регистрация обработчика события pre_checkout_query; payload — *types.PreCheckoutQuery.
func (h *Handlers) PreCheckoutQuery(fn func(ctx Context, query *types.PreCheckoutQuery) error, mw ...MiddlewareFunc) {
	h.register(EventPreCheckoutQuery, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.PreCheckoutQuery)) }, mw)
}

// PurchasedPaidMedia Регистрация обработчика события purchased_paid_media; payload — *types.PaidMediaPurchased.
func (h *Handlers) PurchasedPaidMedia(fn func(ctx Context, purchased *types.PaidMediaPurchased) error, mw ...MiddlewareFunc) {
	h.register(EventPurchasedPaidMedia, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.PaidMediaPurchased)) }, mw)
}

// Poll Регистрация обработчика события poll; payload — *types.Poll.
func (h *Handlers) Poll(fn func(ctx Context, poll *types.Poll) error, mw ...MiddlewareFunc) {
	h.register(EventPoll, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Poll)) }, mw)
}

// PollAnswer Регистрация обработчика события poll_answer; payload — *types.PollAnswer.
func (h *Handlers) PollAnswer(fn func(ctx Context, answer *types.PollAnswer) error, mw ...MiddlewareFunc) {
	h.register(EventPollAnswer, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.PollAnswer)) }, mw)
}

// MyChatMember Регистрация обработчика события my_chat_member; payload — *types.ChatMemberUpdated.
func (h *Handlers) MyChatMember(fn func(ctx Context, updated *types.ChatMemberUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventMyChatMember, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.ChatMemberUpdated)) }, mw)
}

// ChatMember Регистрация обработчика события chat_member; payload — *types.ChatMemberUpdated.
func (h *Handlers) ChatMember(fn func(ctx Context, updated *types.ChatMemberUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventChatMember, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.ChatMemberUpdated)) }, mw)
}

// ChatJoinRequest Регистрация обработчика события chat_join_request; payload — *types.ChatJoinRequest.
func (h *Handlers) ChatJoinRequest(fn func(ctx Context, request *types.ChatJoinRequest) error, mw ...MiddlewareFunc) {
	h.register(EventChatJoinRequest, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.ChatJoinRequest)) }, mw)
}

// ChatBoost Регистрация обработчика события chat_boost; payload — *types.ChatBoostUpdated.
func (h *Handlers) ChatBoost(fn func(ctx Context, updated *types.ChatBoostUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventChatBoost, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.ChatBoostUpdated)) }, mw)
}

// RemovedChatBoost Регистрация обработчика события removed_chat_boost; payload — *types.ChatBoostRemoved.
func (h *Handlers) RemovedChatBoost(fn func(ctx Context, removed *types.ChatBoostRemoved) error, mw ...MiddlewareFunc) {
	h.register(EventRemovedChatBoost, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.ChatBoostRemoved)) }, mw)
}

// ManagedBot Регистрация обработчика события managed_bot; payload — *types.ManagedBotUpdated.
func (h *Handlers) ManagedBot(fn func(ctx Context, updated *types.ManagedBotUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventManagedBot, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.ManagedBotUpdated)) }, mw)
}

// Subscription Регистрация обработчика события subscription; payload — *types.BotSubscriptionUpdated.
func (h *Handlers) Subscription(fn func(ctx Context, updated *types.BotSubscriptionUpdated) error, mw ...MiddlewareFunc) {
	h.register(EventSubscription, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.BotSubscriptionUpdated)) }, mw)
}

// StoppedMessageGeneration Регистрация обработчика события stopped_message_generation; payload — *types.MessageGenerationStopped.
func (h *Handlers) StoppedMessageGeneration(fn func(ctx Context, stopped *types.MessageGenerationStopped) error, mw ...MiddlewareFunc) {
	h.register(EventStoppedMessageGeneration, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.MessageGenerationStopped)) }, mw)
}

// TelegramUser Регистрация обработчика сквозного события telegram_user; payload — *types.User.
func (h *Handlers) TelegramUser(fn func(ctx Context, user *types.User) error, mw ...MiddlewareFunc) {
	h.register(EventTelegramUser, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.User)) }, mw)
}

// MessageText Регистрация обработчика подтипа контента message_text; payload — *types.Message.
func (h *Handlers) MessageText(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageText, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessagePhoto Регистрация обработчика подтипа контента message_photo; payload — *types.Message.
func (h *Handlers) MessagePhoto(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessagePhoto, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageAudio Регистрация обработчика подтипа контента message_audio; payload — *types.Message.
func (h *Handlers) MessageAudio(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageAudio, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageDocument Регистрация обработчика подтипа контента message_document; payload — *types.Message.
func (h *Handlers) MessageDocument(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageDocument, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageSticker Регистрация обработчика подтипа контента message_sticker; payload — *types.Message.
func (h *Handlers) MessageSticker(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageSticker, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageVideo Регистрация обработчика подтипа контента message_video; payload — *types.Message.
func (h *Handlers) MessageVideo(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVideo, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageVideoNote Регистрация обработчика подтипа контента message_video_note; payload — *types.Message.
func (h *Handlers) MessageVideoNote(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVideoNote, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageVoice Регистрация обработчика подтипа контента message_voice; payload — *types.Message.
func (h *Handlers) MessageVoice(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVoice, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessagePoll Регистрация обработчика подтипа контента message_poll; payload — *types.Message.
func (h *Handlers) MessagePoll(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessagePoll, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageLocation Регистрация обработчика подтипа контента message_location; payload — *types.Message.
func (h *Handlers) MessageLocation(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageLocation, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageVenue Регистрация обработчика подтипа контента message_venue; payload — *types.Message.
func (h *Handlers) MessageVenue(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVenue, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageContact Регистрация обработчика подтипа контента message_contact; payload — *types.Message.
func (h *Handlers) MessageContact(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageContact, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageDice Регистрация обработчика подтипа контента message_dice; payload — *types.Message.
func (h *Handlers) MessageDice(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageDice, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageGame Регистрация обработчика подтипа контента message_game; payload — *types.Message.
func (h *Handlers) MessageGame(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageGame, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageInvoice Регистрация обработчика подтипа контента message_invoice; payload — *types.Message.
func (h *Handlers) MessageInvoice(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageInvoice, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageChecklist Регистрация обработчика подтипа контента message_checklist; payload — *types.Message.
func (h *Handlers) MessageChecklist(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageChecklist, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}

// MessageStory Регистрация обработчика подтипа контента message_story; payload — *types.Message.
func (h *Handlers) MessageStory(fn func(ctx Context, message *types.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageStory, func(ctx Context, payload any) error { return fn(ctx, payload.(*types.Message)) }, mw)
}
