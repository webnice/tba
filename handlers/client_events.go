package handlers

import (
	"github.com/gotd/td/tg"
)

// splitUpdates Разбор контейнера обновлений на отдельные обновления и
// сущности пользователей контейнера по идентификаторам.
func splitUpdates(u tg.UpdatesClass) (items []tg.UpdateClass, users map[int64]*tg.User) {
	users = make(map[int64]*tg.User)
	switch v := u.(type) {
	case *tg.Updates:
		items = v.Updates
		addUsers(users, v.Users)
	case *tg.UpdatesCombined:
		items = v.Updates
		addUsers(users, v.Users)
	case *tg.UpdateShort:
		items = []tg.UpdateClass{v.Update}
	case *tg.UpdateShortMessage:
		// Короткое обновление личного сообщения: синтез полного сообщения.
		items = []tg.UpdateClass{&tg.UpdateNewMessage{Message: &tg.Message{
			ID:      v.ID,
			PeerID:  &tg.PeerUser{UserID: v.UserID},
			FromID:  &tg.PeerUser{UserID: v.UserID},
			Message: v.Message,
			Date:    v.Date,
		}}}
		users[v.UserID] = &tg.User{ID: v.UserID}
	case *tg.UpdateShortChatMessage:
		// Короткое обновление сообщения группы: синтез полного сообщения.
		items = []tg.UpdateClass{&tg.UpdateNewMessage{Message: &tg.Message{
			ID:      v.ID,
			PeerID:  &tg.PeerChat{ChatID: v.ChatID},
			FromID:  &tg.PeerUser{UserID: v.FromID},
			Message: v.Message,
			Date:    v.Date,
		}}}
		users[v.FromID] = &tg.User{ID: v.FromID}
	case *tg.UpdateShortSentMessage:
		// Служебное подтверждение отправки: событий не несёт.
	}

	return
}

// addUsers Добавление сущностей пользователей в индекс по идентификаторам.
func addUsers(users map[int64]*tg.User, entities []tg.UserClass) {
	for _, entity := range entities {
		if user, ok := entity.(*tg.User); ok {
			users[user.ID] = user
		}
	}
}

// messageOf Извлечение сообщения из message-подобного обновления.
func messageOf(update tg.UpdateClass) (ret *tg.Message, ok bool) {
	var (
		class tg.MessageClass
	)

	switch u := update.(type) {
	case *tg.UpdateNewMessage:
		class = u.Message
	case *tg.UpdateEditMessage:
		class = u.Message
	case *tg.UpdateNewChannelMessage:
		class = u.Message
	case *tg.UpdateNewScheduledMessage:
		class = u.Message
	case *tg.UpdateEditChannelMessage:
		class = u.Message
	case *tg.UpdateBotCallbackQuery:
		// Сообщение обратного вызова недоступно в обновлении: только
		// идентификатор и пир контекста.
		return
	default:
		return
	}
	if ret, ok = class.(*tg.Message); !ok {
		ret = nil
	}

	return
}

// eventOfUpdate Событие message-подобного обновления.
func eventOfUpdate(update tg.UpdateClass) (ret Event) {
	switch update.(type) {
	case *tg.UpdateEditMessage, *tg.UpdateEditChannelMessage:
		ret = EventEditedMessage
	case *tg.UpdateNewScheduledMessage:
		ret = EventMessage
	default:
		ret = EventMessage
	}

	return
}

// invokeTyped Диспетчеризация событий с типизированной нагрузкой; возвращает
// признак обработки.
func (h *Client) invokeTyped(ctx Context, update tg.UpdateClass) (ret bool) {
	switch u := update.(type) {
	case *tg.UpdateBotInlineQuery:
		ret = h.invoke(ctx, EventInlineQuery, u)
	case *tg.UpdateBotInlineSend:
		ret = h.invoke(ctx, EventChosenInlineResult, u)
	case *tg.UpdateBotCallbackQuery:
		ret = h.invoke(ctx, EventCallbackQuery, u)
	case *tg.UpdateMessagePoll:
		ret = h.invoke(ctx, EventPoll, u)
	case *tg.UpdateMessagePollVote:
		ret = h.invoke(ctx, EventPollAnswer, u)
	case *tg.UpdateBotShippingQuery:
		ret = h.invoke(ctx, EventShippingQuery, u)
	case *tg.UpdateBotPrecheckoutQuery:
		ret = h.invoke(ctx, EventPreCheckoutQuery, u)
	}

	return
}

// invokeSubtypes Вызов подписчиков подтипов контента сообщения; возвращает
// признак обработки.
func (h *Client) invokeSubtypes(ctx Context, message *tg.Message) (ret bool) {
	var (
		media = messageMedia(message)
	)

	if len(media) > 0 {
		if h.invoke(ctx, media[0], message) {
			return true
		}
		// Неизвестный подтип медиа: попытка обработки текстом.
	}
	if message.Message != "" && h.invoke(ctx, EventMessageText, message) {
		return true
	}

	return
}

// messageMedia Событие подтипа контента сообщения по типу медиа.
func messageMedia(message *tg.Message) (ret []Event) {
	switch media := message.Media.(type) {
	case nil:
		// Текстовое сообщение без медиа.
	case *tg.MessageMediaPhoto:
		ret = append(ret, EventMessagePhoto)
	case *tg.MessageMediaDocument:
		ret = append(ret, documentEvent(media.Document)...)
		if len(ret) == 0 {
			ret = append(ret, EventMessageDocument)
		}
	case *tg.MessageMediaGeo, *tg.MessageMediaGeoLive:
		ret = append(ret, EventMessageLocation)
	case *tg.MessageMediaVenue:
		ret = append(ret, EventMessageVenue)
	case *tg.MessageMediaContact:
		ret = append(ret, EventMessageContact)
	case *tg.MessageMediaPoll:
		ret = append(ret, EventMessagePoll)
	case *tg.MessageMediaDice:
		ret = append(ret, EventMessageDice)
	case *tg.MessageMediaGame:
		ret = append(ret, EventMessageGame)
	case *tg.MessageMediaInvoice:
		ret = append(ret, EventMessageInvoice)
	}

	return
}

// documentEvent Событие подтипа документа по атрибутам файла.
func documentEvent(doc tg.DocumentClass) (ret []Event) {
	var (
		attributes []tg.DocumentAttributeClass
		file       *tg.Document
		ok         bool
	)

	if file, ok = doc.(*tg.Document); !ok {
		return
	}
	attributes = file.Attributes
	for _, attribute := range attributes {
		switch attr := attribute.(type) {
		case *tg.DocumentAttributeAudio:
			if attr.Voice {
				ret = append(ret, EventMessageVoice)
			} else {
				ret = append(ret, EventMessageAudio)
			}
		case *tg.DocumentAttributeVideo:
			ret = append(ret, EventMessageVideo)
		case *tg.DocumentAttributeSticker:
			ret = append(ret, EventMessageSticker)
		}
	}

	return
}

// peerID Идентификатор чата пира сообщения; 0 для неизвестного типа пира.
func peerID(peer tg.PeerClass) (ret int64) {
	switch p := peer.(type) {
	case *tg.PeerUser:
		ret = p.UserID
	case *tg.PeerChat:
		ret = p.ChatID
	case *tg.PeerChannel:
		ret = p.ChannelID
	}

	return
}

// Message Регистрирует обработчик новых сообщений.
func (h *Client) Message(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessage, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// EditedMessage Регистрирует обработчик изменённых сообщений.
func (h *Client) EditedMessage(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventEditedMessage, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// TelegramUser Регистрирует сквозной обработчик событий, несущих объект User.
func (h *Client) TelegramUser(fn func(ctx ClientContext, user *tg.User) error, mw ...MiddlewareFunc) {
	h.register(EventTelegramUser, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.User))
	}, mw)
}

// MessageText Регистрирует обработчик текстовых сообщений.
func (h *Client) MessageText(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageText, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessagePhoto Регистрирует обработчик сообщений с фотографией.
func (h *Client) MessagePhoto(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessagePhoto, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageAudio Регистрирует обработчик сообщений с аудиозаписью.
func (h *Client) MessageAudio(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageAudio, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageDocument Регистрирует обработчик сообщений с документом.
func (h *Client) MessageDocument(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageDocument, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageSticker Регистрирует обработчик сообщений со стикером.
func (h *Client) MessageSticker(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageSticker, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageVideo Регистрирует обработчик сообщений с видеозаписью.
func (h *Client) MessageVideo(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVideo, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageVoice Регистрирует обработчик сообщений с голосовым сообщением.
func (h *Client) MessageVoice(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVoice, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessagePoll Регистрирует обработчик сообщений с опросом.
func (h *Client) MessagePoll(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessagePoll, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageLocation Регистрирует обработчик сообщений с геопозицией.
func (h *Client) MessageLocation(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageLocation, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageVenue Регистрирует обработчик сообщений с местом (веню).
func (h *Client) MessageVenue(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageVenue, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageContact Регистрирует обработчик сообщений с контактом.
func (h *Client) MessageContact(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageContact, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageDice Регистрирует обработчик сообщений с кубиком.
func (h *Client) MessageDice(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageDice, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageGame Регистрирует обработчик сообщений с игрой.
func (h *Client) MessageGame(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageGame, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// MessageInvoice Регистрирует обработчик сообщений со счётом.
func (h *Client) MessageInvoice(fn func(ctx ClientContext, message *tg.Message) error, mw ...MiddlewareFunc) {
	h.register(EventMessageInvoice, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.Message))
	}, mw)
}

// InlineQuery Регистрирует обработчик inline-запросов.
func (h *Client) InlineQuery(fn func(ctx ClientContext, query *tg.UpdateBotInlineQuery) error, mw ...MiddlewareFunc) {
	h.register(EventInlineQuery, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.UpdateBotInlineQuery))
	}, mw)
}

// ChosenInlineResult Регистрирует обработчик выбора inline-результата.
func (h *Client) ChosenInlineResult(fn func(ctx ClientContext, result *tg.UpdateBotInlineSend) error, mw ...MiddlewareFunc) {
	h.register(EventChosenInlineResult, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.UpdateBotInlineSend))
	}, mw)
}

// CallbackQuery Регистрирует обработчик обратного вызова.
func (h *Client) CallbackQuery(fn func(ctx ClientContext, query *tg.UpdateBotCallbackQuery) error, mw ...MiddlewareFunc) {
	h.register(EventCallbackQuery, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.UpdateBotCallbackQuery))
	}, mw)
}

// PollAnswer Регистрирует обработчик ответа пользователя в опросе.
func (h *Client) PollAnswer(fn func(ctx ClientContext, answer *tg.UpdateMessagePollVote) error, mw ...MiddlewareFunc) {
	h.register(EventPollAnswer, func(ctx Context, payload any) error {
		return fn(ctx.(ClientContext), payload.(*tg.UpdateMessagePollVote))
	}, mw)
}
