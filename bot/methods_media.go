package bot

import (
	"github.com/webnice/tba/v11/types"
)

// SendPhotoRequest Параметры вызова SendPhoto.
type SendPhotoRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username; пустое значение — чат, указанный в поле reply_parameters.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения, видимого только получателю.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Photo Фотография для отправки; передача файла для загрузки, file_id или URL.
	Photo types.File `json:"photo"`
	// Caption Подпись к фотографии; пустая строка — без подписи.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разметки текста подписи: HTML, MarkdownV2 или пустое значение.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Сущности разметки подписи, переопределяют parse_mode.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Показ подписи над фотографией.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler Скрытие фотографии спойлером.
	HasSpoiler *bool `json:"has_spoiler,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendPhoto Отправка фотографии. При успехе возвращает отправленное сообщение.
func (api *API) SendPhoto(req SendPhotoRequest) (ret types.Message, err error) {
	const methodName = "sendPhoto"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendAudioRequest Параметры вызова SendAudio.
type SendAudioRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username; пустое значение — чат, указанный в поле reply_parameters.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения, видимого только получателю.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Audio Аудиофайл для отправки; передача файла для загрузки, file_id или URL.
	Audio types.File `json:"audio"`
	// Caption Подпись к аудиофайлу; пустая строка — без подписи.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разметки текста подписи: HTML, MarkdownV2 или пустое значение.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Сущности разметки подписи, переопределяют parse_mode.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// Duration Длительность аудиофайла в секундах.
	Duration *int32 `json:"duration,omitempty"`
	// Performer Исполнитель аудиофайла.
	Performer *string `json:"performer,omitempty"`
	// Title Название аудиофайла.
	Title *string `json:"title,omitempty"`
	// Thumbnail Миниатюра аудиофайла; передача файла для загрузки, file_id или URL.
	Thumbnail *types.File `json:"thumbnail,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendAudio Отправка аудиофайла. При успехе возвращает отправленное сообщение.
func (api *API) SendAudio(req SendAudioRequest) (ret types.Message, err error) {
	const methodName = "sendAudio"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendDocumentRequest Параметры вызова SendDocument.
type SendDocumentRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username; пустое значение — чат, указанный в поле reply_parameters.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения, видимого только получателю.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Document Документ для отправки; передача файла для загрузки, file_id или URL.
	Document types.File `json:"document"`
	// Thumbnail Миниатюра документа; передача файла для загрузки, file_id или URL.
	Thumbnail *types.File `json:"thumbnail,omitempty"`
	// Caption Подпись к документу; пустая строка — без подписи.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разметки текста подписи: HTML, MarkdownV2 или пустое значение.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Сущности разметки подписи, переопределяют parse_mode.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// DisableContentTypeDetection Отключение автоматического определения типа документа.
	DisableContentTypeDetection *bool `json:"disable_content_type_detection,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendDocument Отправка документа. При успехе возвращает отправленное сообщение.
func (api *API) SendDocument(req SendDocumentRequest) (ret types.Message, err error) {
	const methodName = "sendDocument"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendVideoRequest Параметры вызова SendVideo.
type SendVideoRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username; пустое значение — чат, указанный в поле reply_parameters.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения, видимого только получателю.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Video Видеофайл для отправки; передача файла для загрузки, file_id или URL.
	Video types.File `json:"video"`
	// Duration Длительность видеофайла в секундах.
	Duration *int32 `json:"duration,omitempty"`
	// Width Ширина видеофайла в пикселях.
	Width *int32 `json:"width,omitempty"`
	// Height Высота видеофайла в пикселях.
	Height *int32 `json:"height,omitempty"`
	// Thumbnail Миниатюра видеофайла; передача файла для загрузки, file_id или URL.
	Thumbnail *types.File `json:"thumbnail,omitempty"`
	// Cover Обложка видеофайла; передача файла для загрузки, file_id или URL.
	Cover *types.File `json:"cover,omitempty"`
	// StartTimestamp Время начала воспроизведения видео в секундах от начала файла.
	StartTimestamp *int64 `json:"start_timestamp,omitempty"`
	// Caption Подпись к видеофайлу; пустая строка — без подписи.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разметки текста подписи: HTML, MarkdownV2 или пустое значение.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Сущности разметки подписи, переопределяют parse_mode.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Показ подписи над видеофайлом.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler Скрытие видеофайла спойлером.
	HasSpoiler *bool `json:"has_spoiler,omitempty"`
	// SupportsStreaming Потоковое воспроизведение видеофайла.
	SupportsStreaming *bool `json:"supports_streaming,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendVideo Отправка видеофайла. При успехе возвращает отправленное сообщение.
func (api *API) SendVideo(req SendVideoRequest) (ret types.Message, err error) {
	const methodName = "sendVideo"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendAnimationRequest Параметры вызова SendAnimation.
type SendAnimationRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username; пустое значение — чат, указанный в поле reply_parameters.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения, видимого только получателю.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Animation Анимация для отправки; передача файла для загрузки, file_id или URL.
	Animation types.File `json:"animation"`
	// Duration Длительность анимации в секундах.
	Duration *int32 `json:"duration,omitempty"`
	// Width Ширина анимации в пикселях.
	Width *int32 `json:"width,omitempty"`
	// Height Высота анимации в пикселях.
	Height *int32 `json:"height,omitempty"`
	// Thumbnail Миниатюра анимации; передача файла для загрузки, file_id или URL.
	Thumbnail *types.File `json:"thumbnail,omitempty"`
	// Caption Подпись к анимации; пустая строка — без подписи.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разметки текста подписи: HTML, MarkdownV2 или пустое значение.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Сущности разметки подписи, переопределяют parse_mode.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Показ подписи над анимацией.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler Скрытие анимации спойлером.
	HasSpoiler *bool `json:"has_spoiler,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendAnimation Отправка анимации. При успехе возвращает отправленное сообщение.
func (api *API) SendAnimation(req SendAnimationRequest) (ret types.Message, err error) {
	const methodName = "sendAnimation"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendVoiceRequest Параметры вызова SendVoice.
type SendVoiceRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username; пустое значение — чат, указанный в поле reply_parameters.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения, видимого только получателю.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Voice Голосовое сообщение для отправки; передача файла для загрузки, file_id или URL.
	Voice types.File `json:"voice"`
	// Caption Подпись к голосовому сообщению; пустая строка — без подписи.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разметки текста подписи: HTML, MarkdownV2 или пустое значение.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Сущности разметки подписи, переопределяют parse_mode.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// Duration Длительность голосового сообщения в секундах.
	Duration *int32 `json:"duration,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendVoice Отправка голосового сообщения. При успехе возвращает отправленное сообщение.
func (api *API) SendVoice(req SendVoiceRequest) (ret types.Message, err error) {
	const methodName = "sendVoice"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendVideoNoteRequest Параметры вызова SendVideoNote.
type SendVideoNoteRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username; пустое значение — чат, указанный в поле reply_parameters.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения, видимого только получателю.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// VideoNote Видеосообщение для отправки; передача файла для загрузки, file_id или URL.
	VideoNote types.File `json:"video_note"`
	// Duration Длительность видеосообщения в секундах.
	Duration *int32 `json:"duration,omitempty"`
	// Length Длина видеосообщения в пикселях.
	Length *int64 `json:"length,omitempty"`
	// Thumbnail Миниатюра видеосообщения; передача файла для загрузки, file_id или URL.
	Thumbnail *types.File `json:"thumbnail,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendVideoNote Отправка видеосообщения. При успехе возвращает отправленное сообщение.
func (api *API) SendVideoNote(req SendVideoNoteRequest) (ret types.Message, err error) {
	const methodName = "sendVideoNote"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendLivePhotoRequest Параметры вызова SendLivePhoto.
type SendLivePhotoRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username; пустое значение — чат, указанный в поле reply_parameters.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения, видимого только получателю.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// LivePhoto Короткий видеофайл живого фото для отправки; передача файла для загрузки, file_id или URL.
	LivePhoto types.File `json:"live_photo"`
	// Photo Фотография живого фото для отправки; передача файла для загрузки, file_id или URL.
	Photo types.File `json:"photo"`
	// Caption Подпись к живому фото; пустая строка — без подписи.
	Caption *string `json:"caption,omitempty"`
	// ParseMode Режим разметки текста подписи: HTML, MarkdownV2 или пустое значение.
	ParseMode *string `json:"parse_mode,omitempty"`
	// CaptionEntities Сущности разметки подписи, переопределяют parse_mode.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Показ подписи над живым фото.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler Скрытие живого фото спойлером.
	HasSpoiler *bool `json:"has_spoiler,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendLivePhoto Отправка живого фото. При успехе возвращает отправленное сообщение.
func (api *API) SendLivePhoto(req SendLivePhotoRequest) (ret types.Message, err error) {
	const methodName = "sendLivePhoto"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendStickerRequest Параметры вызова SendSticker.
type SendStickerRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое отправляется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username; пустое значение — чат, указанный в поле reply_parameters.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Идентификатор топика форума, в который отправляется сообщение.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор топика личных сообщений, в который отправляется сообщение.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения, видимого только получателю.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Sticker Стикер для отправки; передача файла для загрузки, file_id или URL.
	Sticker types.File `json:"sticker"`
	// Emoji Эмодзи, ассоциированный со стикером.
	Emoji *string `json:"emoji,omitempty"`
	// DisableNotification Отправка сообщения без звука.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Запрет сохранения и пересылки сообщения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешение платной трансляции сообщения в каналы.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Идентификатор эффекта сообщения.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемого поста.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Параметры ответа на сообщение.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительный интерфейс сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendSticker Отправка стикера. При успехе возвращает отправленное сообщение.
func (api *API) SendSticker(req SendStickerRequest) (ret types.Message, err error) {
	const methodName = "sendSticker"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SetChatPhotoRequest Параметры вызова SetChatPhoto.
type SetChatPhotoRequest struct {
	// ChatID Уникальный идентификатор целевого чата или имя канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// Photo Новое фото чата; передаётся содержимым.
	Photo types.File `json:"photo"`
}

// SetChatPhoto Установка нового фото чата. При успехе возвращает true.
func (api *API) SetChatPhoto(req SetChatPhotoRequest) (err error) {
	const methodName = "setChatPhoto"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetMyProfilePhotoRequest Параметры вызова SetMyProfilePhoto.
type SetMyProfilePhotoRequest struct {
	// Photo Новое фото профиля бота.
	Photo types.InputProfilePhoto `json:"photo"`
}

// SetMyProfilePhoto Установка нового фото профиля бота.
func (api *API) SetMyProfilePhoto(req SetMyProfilePhotoRequest) (err error) {
	const methodName = "setMyProfilePhoto"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetBusinessAccountProfilePhotoRequest Параметры вызова SetBusinessAccountProfilePhoto.
type SetBusinessAccountProfilePhotoRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения.
	BusinessConnectionID string `json:"business_connection_id"`
	// Photo Новое фото профиля бизнес-аккаунта.
	Photo types.InputProfilePhoto `json:"photo"`
	// IsPublic Передаётся True, чтобы установить общедоступное фото профиля.
	IsPublic *bool `json:"is_public,omitempty"`
}

// SetBusinessAccountProfilePhoto Установка фото профиля бизнес-аккаунта.
func (api *API) SetBusinessAccountProfilePhoto(req SetBusinessAccountProfilePhotoRequest) (err error) {
	const methodName = "setBusinessAccountProfilePhoto"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}
