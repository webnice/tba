package bot

import (
	"errors"

	"github.com/webnice/tba/v11/types"
)

// SendMediaGroupRequest Параметры вызова SendMediaGroup.
type SendMediaGroupRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// Media Медиа-объекты для отправки группой от 2 до 10 элементов.
	Media []types.InputMedia `json:"media"`
	// DisableNotification Отправка сообщений без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщений.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщений в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
}

// Validate Проверка числа медиа-объектов в группе.
func (r SendMediaGroupRequest) Validate() (err error) {
	const errMediaCount = "параметр media должен содержать от 2 до 10 элементов"

	if len(r.Media) < 2 || len(r.Media) > 10 {
		err = errors.New(errMediaCount)
	}

	return
}

// SendMediaGroup Отправка группы медиа-файлов. При успехе возвращает
// отправленные сообщения.
func (api *API) SendMediaGroup(req SendMediaGroupRequest) (ret []types.Message, err error) {
	const methodName = "sendMediaGroup"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendPaidMediaRequest Параметры вызова SendPaidMedia.
type SendPaidMediaRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// StarCount Число звёзд Telegram Stars для оплаты медиа.
	StarCount int64 `json:"star_count"`
	// Media Платные медиа-объекты для отправки.
	Media []types.InputPaidMedia `json:"media"`
	// Payload Данные полезной нагрузки для платного медиа; пустая строка — без данных.
	Payload *string `json:"payload,omitempty"`
	// Caption Подпись к медиа; пустая строка — без подписи.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разметки текста подписи: HTML, MarkdownV2 или пустое значение.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Сущности разметки подписи, переопределяют parse_mode.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Показ подписи над медиа.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendPaidMedia Отправка платного медиа. При успехе возвращает отправленное
// сообщение.
func (api *API) SendPaidMedia(req SendPaidMediaRequest) (ret types.Message, err error) {
	const methodName = "sendPaidMedia"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}
