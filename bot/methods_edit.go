package bot

import (
	"errors"

	"github.com/webnice/tba/v11/types"
)

// EditMessageCaptionRequest Параметры вызова EditMessageCaption: цель — либо
// идентификатор встроенного сообщения, либо пара чат + сообщение.
type EditMessageCaptionRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отредактировано сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя канала в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageID Идентификатор редактируемого сообщения.
	MessageID *int64 `json:"message_id,omitempty"`
	// InlineMessageID Идентификатор встроенного сообщения.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	// Caption Новая подпись сообщения, 0-1024 символов после разбора сущностей.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи сообщения.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей, встречающихся в подписи сообщения.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Показывает подпись над медиа сообщения.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup Новая встроенная клавиатура.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка однозначности цели редактирования.
//
//goland:noinspection DuplicatedCode
func (r EditMessageCaptionRequest) Validate() (err error) {
	const (
		errTargetConflict      = "указаны одновременно inline_message_id и пара chat_id + message_id"
		errTargetRequired      = "требуется либо inline_message_id, либо пара chat_id + message_id"
		errMessageIDChatIDPair = "параметр message_id требует указания chat_id"
	)

	switch {
	case r.InlineMessageID != nil && (r.ChatID != nil || r.MessageID != nil):
		err = errors.New(errTargetConflict)
	case r.InlineMessageID == nil && r.ChatID == nil && r.MessageID == nil:
		err = errors.New(errTargetRequired)
	case r.ChatID == nil && r.MessageID != nil:
		err = errors.New(errMessageIDChatIDPair)
	}

	return
}

// EditMessageCaption Редактирование подписи сообщения. При успехе для обычного
// сообщения возвращает отредактированное сообщение; для встроенного сообщения
// возвращает пустое значение Message.
func (api *API) EditMessageCaption(req EditMessageCaptionRequest) (ret types.Message, err error) {
	const methodName = "editMessageCaption"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// EditMessageReplyMarkupRequest Параметры вызова EditMessageReplyMarkup: цель —
// либо идентификатор встроенного сообщения, либо пара чат + сообщение.
type EditMessageReplyMarkupRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отредактировано сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя канала в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageID Идентификатор редактируемого сообщения.
	MessageID *int64 `json:"message_id,omitempty"`
	// InlineMessageID Идентификатор встроенного сообщения.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	// ReplyMarkup Новая встроенная клавиатура.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка однозначности цели редактирования.
//
//goland:noinspection DuplicatedCode
func (r EditMessageReplyMarkupRequest) Validate() (err error) {
	const (
		errTargetConflict      = "указаны одновременно inline_message_id и пара chat_id + message_id"
		errTargetRequired      = "требуется либо inline_message_id, либо пара chat_id + message_id"
		errMessageIDChatIDPair = "параметр message_id требует указания chat_id"
	)

	switch {
	case r.InlineMessageID != nil && (r.ChatID != nil || r.MessageID != nil):
		err = errors.New(errTargetConflict)
	case r.InlineMessageID == nil && r.ChatID == nil && r.MessageID == nil:
		err = errors.New(errTargetRequired)
	case r.ChatID == nil && r.MessageID != nil:
		err = errors.New(errMessageIDChatIDPair)
	}

	return
}

// EditMessageReplyMarkup Редактирование встроенной клавиатуры сообщения. При
// успехе для обычного сообщения возвращает отредактированное сообщение; для
// встроенного сообщения возвращает пустое значение Message.
func (api *API) EditMessageReplyMarkup(req EditMessageReplyMarkupRequest) (ret types.Message, err error) {
	const methodName = "editMessageReplyMarkup"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// EditMessageLiveLocationRequest Параметры вызова EditMessageLiveLocation: цель —
// либо идентификатор встроенного сообщения, либо пара чат + сообщение.
type EditMessageLiveLocationRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отредактировано сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя канала в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageID Идентификатор редактируемого сообщения.
	MessageID *int64 `json:"message_id,omitempty"`
	// InlineMessageID Идентификатор встроенного сообщения.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	// Latitude Широта нового местоположения.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота нового местоположения.
	Longitude float64 `json:"longitude"`
	// LivePeriod Новый период в секундах, в течение которого геопозицию можно обновлять.
	LivePeriod *int64 `json:"live_period,omitempty"`
	// HorizontalAccuracy Радиус неопределённости геопозиции в метрах; 0-1500.
	HorizontalAccuracy *float64 `json:"horizontal_accuracy,omitempty"`
	// Heading Направление движения пользователя в градусах; от 1 до 360, если указано.
	Heading *int64 `json:"heading,omitempty"`
	// ProximityAlertRadius Максимальное расстояние для оповещений о приближении, в метрах; от 1 до 100000, если указано.
	ProximityAlertRadius *int64 `json:"proximity_alert_radius,omitempty"`
	// ReplyMarkup Новая встроенная клавиатура.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка однозначности цели редактирования.
//
//goland:noinspection DuplicatedCode
func (r EditMessageLiveLocationRequest) Validate() (err error) {
	const (
		errTargetConflict      = "указаны одновременно inline_message_id и пара chat_id + message_id"
		errTargetRequired      = "требуется либо inline_message_id, либо пара chat_id + message_id"
		errMessageIDChatIDPair = "параметр message_id требует указания chat_id"
	)

	switch {
	case r.InlineMessageID != nil && (r.ChatID != nil || r.MessageID != nil):
		err = errors.New(errTargetConflict)
	case r.InlineMessageID == nil && r.ChatID == nil && r.MessageID == nil:
		err = errors.New(errTargetRequired)
	case r.ChatID == nil && r.MessageID != nil:
		err = errors.New(errMessageIDChatIDPair)
	}

	return
}

// EditMessageLiveLocation Редактирование геопозиции в реальном времени. При
// успехе для обычного сообщения возвращает отредактированное сообщение; для
// встроенного сообщения возвращает пустое значение Message.
func (api *API) EditMessageLiveLocation(req EditMessageLiveLocationRequest) (ret types.Message, err error) {
	const methodName = "editMessageLiveLocation"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// StopMessageLiveLocationRequest Параметры вызова StopMessageLiveLocation: цель —
// либо идентификатор встроенного сообщения, либо пара чат + сообщение.
type StopMessageLiveLocationRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отредактировано сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя канала в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageID Идентификатор сообщения с геопозицией в реальном времени для остановки.
	MessageID *int64 `json:"message_id,omitempty"`
	// InlineMessageID Идентификатор встроенного сообщения.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	// ReplyMarkup Новая встроенная клавиатура.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка однозначности цели редактирования.
//
//goland:noinspection DuplicatedCode
func (r StopMessageLiveLocationRequest) Validate() (err error) {
	const (
		errTargetConflict      = "указаны одновременно inline_message_id и пара chat_id + message_id"
		errTargetRequired      = "требуется либо inline_message_id, либо пара chat_id + message_id"
		errMessageIDChatIDPair = "параметр message_id требует указания chat_id"
	)

	switch {
	case r.InlineMessageID != nil && (r.ChatID != nil || r.MessageID != nil):
		err = errors.New(errTargetConflict)
	case r.InlineMessageID == nil && r.ChatID == nil && r.MessageID == nil:
		err = errors.New(errTargetRequired)
	case r.ChatID == nil && r.MessageID != nil:
		err = errors.New(errMessageIDChatIDPair)
	}

	return
}

// StopMessageLiveLocation Остановка геопозиции в реальном времени. При успехе
// для обычного сообщения возвращает отредактированное сообщение; для
// встроенного сообщения возвращает пустое значение Message.
func (api *API) StopMessageLiveLocation(req StopMessageLiveLocationRequest) (ret types.Message, err error) {
	const methodName = "stopMessageLiveLocation"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// DeleteMessageRequest Параметры вызова DeleteMessage.
type DeleteMessageRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageID Идентификатор сообщения для удаления.
	MessageID int64 `json:"message_id"`
}

// DeleteMessage Удаление сообщения. При успехе возвращает true.
func (api *API) DeleteMessage(req DeleteMessageRequest) (err error) {
	const methodName = "deleteMessage"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteMessagesRequest Параметры вызова DeleteMessages.
type DeleteMessagesRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageIDs Список из 1-100 идентификаторов сообщений для удаления.
	MessageIDs []int64 `json:"message_ids"`
}

// DeleteMessages Удаление нескольких сообщений. При успехе возвращает true.
func (api *API) DeleteMessages(req DeleteMessagesRequest) (err error) {
	const methodName = "deleteMessages"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetMessageReactionRequest Параметры вызова SetMessageReaction.
type SetMessageReactionRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageID Идентификатор целевого сообщения.
	MessageID int64 `json:"message_id"`
	// Reaction Список типов реакций для установки на сообщении.
	Reaction []types.ReactionType `json:"reaction,omitempty"`
	// IsBig Устанавливает реакцию с большой анимацией.
	IsBig *bool `json:"is_big,omitempty"`
}

// SetMessageReaction Установка реакций на сообщении. При успехе возвращает true.
func (api *API) SetMessageReaction(req SetMessageReactionRequest) (err error) {
	const methodName = "setMessageReaction"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}
