package bot

import (
	"github.com/webnice/tba/v11/types"
)

// ForwardMessageRequest Параметры вызова ForwardMessage.
type ForwardMessageRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп форумов и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор темы прямых сообщений, в которую будет переслано сообщение; обязателен для чата прямых сообщений.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// FromChatID Уникальный идентификатор чата исходного сообщения или имя пользователя бота, супергруппы или канала в формате @username.
	FromChatID types.ChatID `json:"from_chat_id"`
	// VideoStartTimestamp Новая начальная метка времени пересланного видео в сообщении.
	VideoStartTimestamp *int64 `json:"video_start_timestamp,omitempty"`
	// DisableNotification Отправляет сообщение бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое пересланного сообщения от пересылки и сохранения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// MessageEffectID Уникальный идентификатор эффекта сообщения; доступно только при пересылке в личные чаты.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемой публикации; только для чатов прямых сообщений.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// MessageID Идентификатор сообщения в чате, указанном в FromChatID.
	MessageID int64 `json:"message_id"`
}

// ForwardMessage Пересылка сообщения. При успехе возвращает отправленное сообщение.
func (api *API) ForwardMessage(req ForwardMessageRequest) (ret types.Message, err error) {
	const methodName = "forwardMessage"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// ForwardMessagesRequest Параметры вызова ForwardMessages.
type ForwardMessagesRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп форумов и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор темы прямых сообщений, в которую будут пересланы сообщения; обязателен для чата прямых сообщений.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// FromChatID Уникальный идентификатор чата исходных сообщений или имя пользователя бота, супергруппы или канала в формате @username.
	FromChatID types.ChatID `json:"from_chat_id"`
	// MessageIDs Идентификаторы сообщений в чате, указанном в FromChatID.
	MessageIDs []int64 `json:"message_ids"`
	// DisableNotification Отправляет сообщения бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое пересланных сообщений от пересылки и сохранения.
	ProtectContent *bool `json:"protect_content,omitempty"`
}

// ForwardMessages Пересылка нескольких сообщений. При успехе возвращает список
// идентификаторов отправленных сообщений.
func (api *API) ForwardMessages(req ForwardMessagesRequest) (ret []types.MessageID, err error) {
	const methodName = "forwardMessages"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// CopyMessageRequest Параметры вызова CopyMessage.
type CopyMessageRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп форумов и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор темы прямых сообщений, в которую будет скопировано сообщение; обязателен для чата прямых сообщений.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// FromChatID Уникальный идентификатор чата исходного сообщения или имя пользователя бота, супергруппы или канала в формате @username.
	FromChatID types.ChatID `json:"from_chat_id"`
	// MessageID Идентификатор сообщения в чате, указанном в FromChatID.
	MessageID int64 `json:"message_id"`
	// VideoStartTimestamp Новая начальная метка времени скопированного видео в сообщении.
	VideoStartTimestamp *int64 `json:"video_start_timestamp,omitempty"`
	// Caption Новая подпись сообщения, 0-1024 символов после разбора сущностей.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи сообщения.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей, встречающихся в подписи; можно указать вместо ParseMode.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Показывает подпись над медиа сообщения.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// DisableNotification Отправляет сообщение бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое сообщения от пересылки и сохранения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешает до 1000 сообщений в секунду за плату в Telegram Stars.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Уникальный идентификатор эффекта сообщения; доступно только для личных чатов.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемой публикации; только для чатов прямых сообщений.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Описание сообщения, на которое нужно ответить.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительные параметры интерфейса сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// CopyMessage Копирование сообщения. При успехе возвращает идентификатор
// отправленного сообщения.
func (api *API) CopyMessage(req CopyMessageRequest) (ret types.MessageID, err error) {
	const methodName = "copyMessage"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// CopyMessagesRequest Параметры вызова CopyMessages.
type CopyMessagesRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп форумов и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор темы прямых сообщений, в которую будут скопированы сообщения; обязателен для чата прямых сообщений.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// FromChatID Уникальный идентификатор чата исходных сообщений или имя пользователя бота, супергруппы или канала в формате @username.
	FromChatID types.ChatID `json:"from_chat_id"`
	// MessageIDs Идентификаторы сообщений в чате, указанном в FromChatID.
	MessageIDs []int64 `json:"message_ids"`
	// DisableNotification Отправляет сообщения бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое сообщений от пересылки и сохранения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// RemoveCaption Удаляет подписи скопированных сообщений.
	RemoveCaption *bool `json:"remove_caption,omitempty"`
}

// CopyMessages Копирование нескольких сообщений. При успехе возвращает список
// идентификаторов отправленных сообщений.
func (api *API) CopyMessages(req CopyMessagesRequest) (ret []types.MessageID, err error) {
	const methodName = "copyMessages"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}
