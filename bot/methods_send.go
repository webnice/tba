package bot

import (
	"errors"

	"github.com/webnice/tba/v11/types"
)

// SendMessageRequest Параметры вызова SendMessage.
type SendMessageRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отправлено сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого канала в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Уникальный идентификатор целевой темы форума.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор темы прямых сообщений.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения для отправки.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Text Текст отправляемого сообщения, 1-4096 символов после разбора сущностей.
	Text string `json:"text"`
	// ParseMode Режим разбора сущностей в тексте сообщения.
	ParseMode *string `json:"parse_mode,omitempty"`
	// Entities Список специальных сущностей, встречающихся в тексте сообщения.
	Entities []types.MessageEntity `json:"entities,omitempty"`
	// LinkPreviewOptions Параметры генерации предпросмотра ссылок для сообщения.
	LinkPreviewOptions *types.LinkPreviewOptions `json:"link_preview_options,omitempty"`
	// DisableNotification Отправляет сообщение бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое отправленного сообщения от пересылки и сохранения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешает до 1000 сообщений в секунду за плату в Telegram Stars.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Уникальный идентификатор эффекта сообщения; только для личных чатов.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемой публикации; только для чатов прямых сообщений.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Описание сообщения, на которое нужно ответить.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительные параметры интерфейса сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса.
func (r SendMessageRequest) Validate() (err error) {
	const errEmptyText = "параметр text не может быть пустым"

	if r.Text == "" {
		err = errors.New(errEmptyText)
	}

	return
}

// SendMessage Отправка текстовых сообщений. При успехе возвращает отправленное сообщение.
func (api *API) SendMessage(req SendMessageRequest) (ret types.Message, err error) {
	const methodName = "sendMessage"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// EditMessageTextRequest Параметры вызова EditMessageText: цель — либо
// идентификатор встроенного сообщения, либо пара чат + сообщение.
type EditMessageTextRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отредактировано сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя канала в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageID Идентификатор редактируемого сообщения.
	MessageID *int64 `json:"message_id,omitempty"`
	// InlineMessageID Идентификатор встроенного сообщения.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	// Text Новый текст сообщения, 1-4096 символов после разбора сущностей.
	Text string `json:"text"`
	// ParseMode Режим разбора сущностей в тексте сообщения.
	ParseMode *string `json:"parse_mode,omitempty"`
	// Entities Список специальных сущностей, встречающихся в тексте сообщения.
	Entities []types.MessageEntity `json:"entities,omitempty"`
	// LinkPreviewOptions Параметры генерации предпросмотра ссылок для сообщения.
	LinkPreviewOptions *types.LinkPreviewOptions `json:"link_preview_options,omitempty"`
	// RichMessage Новое расширенное содержимое сообщения; обязательно, если не указан текст.
	RichMessage *types.InputRichMessage `json:"rich_message,omitempty"`
	// ReplyMarkup Новая встроенная клавиатура.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка однозначности цели редактирования и обязательных полей.
func (r EditMessageTextRequest) Validate() (err error) {
	const (
		errContentRequired     = "требуется либо параметр text, либо параметр rich_message"
		errTargetConflict      = "указаны одновременно inline_message_id и пара chat_id + message_id"
		errTargetRequired      = "требуется либо inline_message_id, либо пара chat_id + message_id"
		errMessageIDChatIDPair = "параметр message_id требует указания chat_id"
	)

	switch {
	case r.Text == "" && r.RichMessage == nil:
		err = errors.New(errContentRequired)
	case r.InlineMessageID != nil && (r.ChatID != nil || r.MessageID != nil):
		err = errors.New(errTargetConflict)
	case r.InlineMessageID == nil && r.ChatID == nil && r.MessageID == nil:
		err = errors.New(errTargetRequired)
	case r.ChatID == nil && r.MessageID != nil:
		err = errors.New(errMessageIDChatIDPair)
	}

	return
}

// EditMessageText Редактирование текста сообщения. При успехе для обычного
// сообщения возвращает отредактированное сообщение; для встроенного сообщения
// возвращает пустое значение Message.
func (api *API) EditMessageText(req EditMessageTextRequest) (ret types.Message, err error) {
	const methodName = "editMessageText"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}
