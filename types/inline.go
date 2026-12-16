package types

import (
	"encoding/json"
	"fmt"
)

// InlineQuery Этот объект представляет входящий встроенный запрос. Когда пользователь отправляет пустой запрос, ваш бот может вернуть некоторые стандартные или популярные.
type InlineQuery struct {
	// ID Уникальный идентификатор этого запроса.
	ID string `json:"id"`
	// From Отправитель.
	From User `json:"from"`
	// Query Текст запроса (до 256 символов).
	Query string `json:"query"`
	// Offset Смещение результатов, которые нужно вернуть, может контролироваться ботом.
	Offset string `json:"offset"`
	// ChatType Тип чата, из которого был отправлен встроенный запрос. Может быть “sender” для личного чата с отправителем встроенного запроса, “private”, “group”.
	ChatType string `json:"chat_type,omitempty"`
	// Location Геопозиция отправителя, только для ботов, включивших запрос геопозиции пользователя через @BotFather или с помощью параметра needs_inline_query_location метода.
	Location *Location `json:"location,omitempty"`
}

// InlineQueryResultsButton Этот объект представляет кнопку, отображаемую над результатами встроенного запроса. Должно использоваться ровно одно необязательное поле.
type InlineQueryResultsButton struct {
	// Text Текст метки на кнопке.
	Text string `json:"text"`
	// WebApp Описание Web App, которое будет запущено при нажатии пользователем кнопки. Web App сможет вернуться во встроенный режим методом switchInlineQuery внутри Web.
	WebApp *WebAppInfo `json:"web_app,omitempty"`
	// StartParameter Параметр диплинкинга для сообщения /start, отправляемого боту при нажатии пользователем кнопки. 1–64 символа, разрешены только `A-Z `, `a-z `, `0-9 `, `_ ` и.
	StartParameter string `json:"start_parameter,omitempty"`
}

// InlineQueryResultArticle Представляет ссылку на статью или веб-страницу.
type InlineQueryResultArticle struct {
	// Type Тип результата, должно быть article.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// Title Заголовок результата.
	Title string `json:"title"`
	// InputMessageContent Содержание сообщения для отправки.
	InputMessageContent InputMessageContent `json:"input_message_content"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// URL URL результата.
	URL string `json:"url,omitempty"`
	// Description Краткое описание результата.
	Description string `json:"description,omitempty"`
	// ThumbnailURL URL миниатюры для результата.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// ThumbnailWidth Ширина миниатюры.
	ThumbnailWidth int32 `json:"thumbnail_width,omitempty"`
	// ThumbnailHeight Высота миниатюры.
	ThumbnailHeight int32 `json:"thumbnail_height,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultArticle с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrArticle *InlineQueryResultArticle) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultArticle: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultArticleAlias InlineQueryResultArticle
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultArticleAlias
		}{inlineQueryResultArticleAlias: (*inlineQueryResultArticleAlias)(iqrArticle)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrArticle.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultPhoto Представляет ссылку на фото. По умолчанию это фото будет отправлено пользователем с необязательной подписью. В качестве альтернативы вы можете использовать.
type InlineQueryResultPhoto struct {
	// Type Тип результата, должен быть photo.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// PhotoURL Корректный URL фотографии. Фотография должна быть в формате JPEG. Размер фотографии не должен превышать 5MB.
	PhotoURL string `json:"photo_url"`
	// ThumbnailURL URL миниатюры для фотографии.
	ThumbnailURL string `json:"thumbnail_url"`
	// PhotoWidth Ширина фотографии.
	PhotoWidth int32 `json:"photo_width,omitempty"`
	// PhotoHeight Высота фотографии.
	PhotoHeight int32 `json:"photo_height,omitempty"`
	// Title Заголовок результата.
	Title string `json:"title,omitempty"`
	// Description Краткое описание результата.
	Description string `json:"description,omitempty"`
	// Caption Подпись фотографии для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи фото. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо фотографии.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultPhoto с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrPhoto *InlineQueryResultPhoto) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultPhoto: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultPhotoAlias InlineQueryResultPhoto
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultPhotoAlias
		}{inlineQueryResultPhotoAlias: (*inlineQueryResultPhotoAlias)(iqrPhoto)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrPhoto.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultGif Представляет ссылку на анимированный GIF-файл. По умолчанию этот анимированный GIF-файл будет отправлен пользователем с необязательной подписью. В качестве.
type InlineQueryResultGif struct {
	// Type Тип результата, должен быть gif.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// GifURL Корректный URL файла GIF.
	GifURL string `json:"gif_url"`
	// GifWidth Ширина GIF.
	GifWidth int32 `json:"gif_width,omitempty"`
	// GifHeight Высота GIF.
	GifHeight int32 `json:"gif_height,omitempty"`
	// GifDuration Длительность GIF в секундах.
	GifDuration int32 `json:"gif_duration,omitempty"`
	// ThumbnailURL URL статической (JPEG или GIF) или анимированной (MPEG4) миниатюры для результата.
	ThumbnailURL string `json:"thumbnail_url"`
	// ThumbnailMimeType MIME-тип миниатюры: один из “image/jpeg”, “image/gif” или “video/mp4”. По умолчанию “image/jpeg”.
	ThumbnailMimeType string `json:"thumbnail_mime_type,omitempty"`
	// Title Заголовок результата.
	Title string `json:"title,omitempty"`
	// Caption Подпись GIF-файла для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо GIF-анимации.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultGif с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrGif *InlineQueryResultGif) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultGif: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultGifAlias InlineQueryResultGif
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultGifAlias
		}{inlineQueryResultGifAlias: (*inlineQueryResultGifAlias)(iqrGif)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrGif.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultMpeg4Gif Представляет ссылку на видеоанимацию (видео H.264/MPEG-4 AVC без звука). По умолчанию этот анимированный файл MPEG-4 будет отправлен пользователем с.
type InlineQueryResultMpeg4Gif struct {
	// Type Тип результата, должен быть mpeg4_gif.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// Mpeg4URL Корректный URL файла MPEG4.
	Mpeg4URL string `json:"mpeg4_url"`
	// Mpeg4Width Ширина видео.
	Mpeg4Width int32 `json:"mpeg4_width,omitempty"`
	// Mpeg4Height Высота видео.
	Mpeg4Height int32 `json:"mpeg4_height,omitempty"`
	// Mpeg4Duration Длительность видео в секундах.
	Mpeg4Duration int32 `json:"mpeg4_duration,omitempty"`
	// ThumbnailURL URL статической (JPEG или GIF) или анимированной (MPEG4) миниатюры для результата.
	ThumbnailURL string `json:"thumbnail_url"`
	// ThumbnailMimeType MIME-тип миниатюры: один из “image/jpeg”, “image/gif” или “video/mp4”. По умолчанию “image/jpeg”.
	ThumbnailMimeType string `json:"thumbnail_mime_type,omitempty"`
	// Title Заголовок результата.
	Title string `json:"title,omitempty"`
	// Caption Подпись файла MPEG-4 для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо видеоанимации.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultMpeg4Gif с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrmGif *InlineQueryResultMpeg4Gif) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultMpeg4Gif: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultMpeg4GifAlias InlineQueryResultMpeg4Gif
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultMpeg4GifAlias
		}{inlineQueryResultMpeg4GifAlias: (*inlineQueryResultMpeg4GifAlias)(iqrmGif)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrmGif.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultVideo Представляет ссылку на страницу со встроенным видеоплеером или на видеофайл. По умолчанию этот видеофайл будет отправлен пользователем с необязательной.
type InlineQueryResultVideo struct {
	// Type Тип результата, должен быть video.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// VideoURL Корректный URL встроенного видеоплеера или видеофайла.
	VideoURL string `json:"video_url"`
	// MimeType MIME-тип содержимого URL видео: “text/html” или “video/mp4”.
	MimeType string `json:"mime_type"`
	// ThumbnailURL URL миниатюры (только JPEG) для видео.
	ThumbnailURL string `json:"thumbnail_url"`
	// Title Заголовок результата.
	Title string `json:"title"`
	// Caption Подпись видео для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи к видео. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// VideoWidth Ширина видео.
	VideoWidth int32 `json:"video_width,omitempty"`
	// VideoHeight Высота видео.
	VideoHeight int32 `json:"video_height,omitempty"`
	// VideoDuration Длительность видео в секундах.
	VideoDuration int32 `json:"video_duration,omitempty"`
	// Description Краткое описание результата.
	Description string `json:"description,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо видео. Это поле обязательно, если InlineQueryResultVideo используется для отправки HTML-страницы в качестве результата.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultVideo с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrVideo *InlineQueryResultVideo) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultVideo: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultVideoAlias InlineQueryResultVideo
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultVideoAlias
		}{inlineQueryResultVideoAlias: (*inlineQueryResultVideoAlias)(iqrVideo)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrVideo.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultAudio Представляет ссылку на аудиофайл MP3. По умолчанию этот аудиофайл будет отправлен пользователем. В качестве альтернативы вы можете использовать.
type InlineQueryResultAudio struct {
	// Type Тип результата, должно быть audio.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// AudioURL Корректный URL аудиофайла.
	AudioURL string `json:"audio_url"`
	// Title Заголовок.
	Title string `json:"title"`
	// Caption Подпись, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи аудио. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// Performer Исполнитель.
	Performer string `json:"performer,omitempty"`
	// AudioDuration Длительность аудио в секундах.
	AudioDuration int32 `json:"audio_duration,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо аудио.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultAudio с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrAudio *InlineQueryResultAudio) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultAudio: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultAudioAlias InlineQueryResultAudio
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultAudioAlias
		}{inlineQueryResultAudioAlias: (*inlineQueryResultAudioAlias)(iqrAudio)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrAudio.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultVoice Представляет ссылку на голосовую запись в контейнере .OGG, закодированную с помощью OPUS. По умолчанию эта голосовая запись будет отправлена пользователем. В.
type InlineQueryResultVoice struct {
	// Type Тип результата, должен быть voice.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// VoiceURL Корректный URL голосовой записи.
	VoiceURL string `json:"voice_url"`
	// Title Название записи.
	Title string `json:"title"`
	// Caption Подпись, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи к голосовому сообщению. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// VoiceDuration Длительность записи в секундах.
	VoiceDuration int32 `json:"voice_duration,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо голосовой записи.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultVoice с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrVoice *InlineQueryResultVoice) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultVoice: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultVoiceAlias InlineQueryResultVoice
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultVoiceAlias
		}{inlineQueryResultVoiceAlias: (*inlineQueryResultVoiceAlias)(iqrVoice)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrVoice.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultDocument Представляет ссылку на файл. По умолчанию этот файл будет отправлен пользователем с необязательной подписью. В качестве альтернативы вы можете использовать.
type InlineQueryResultDocument struct {
	// Type Тип результата, должно быть document.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// Title Заголовок результата.
	Title string `json:"title"`
	// Caption Подпись документа для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи документа. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// DocumentURL Корректный URL файла.
	DocumentURL string `json:"document_url"`
	// MimeType MIME-тип содержимого файла: “application/pdf” или “application/zip”.
	MimeType string `json:"mime_type"`
	// Description Краткое описание результата.
	Description string `json:"description,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо файла.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
	// ThumbnailURL URL миниатюры (только JPEG) для файла.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// ThumbnailWidth Ширина миниатюры.
	ThumbnailWidth int32 `json:"thumbnail_width,omitempty"`
	// ThumbnailHeight Высота миниатюры.
	ThumbnailHeight int32 `json:"thumbnail_height,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultDocument с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrDocument *InlineQueryResultDocument) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultDocument: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultDocumentAlias InlineQueryResultDocument
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultDocumentAlias
		}{inlineQueryResultDocumentAlias: (*inlineQueryResultDocumentAlias)(iqrDocument)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrDocument.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultLocation Представляет геопозицию на карте. По умолчанию геопозиция будет отправлена пользователем. В качестве альтернативы вы можете использовать input_message_content.
type InlineQueryResultLocation struct {
	// Type Тип результата, должен быть location.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// Latitude Широта местоположения в градусах.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота местоположения в градусах.
	Longitude float64 `json:"longitude"`
	// Title Название местоположения.
	Title string `json:"title"`
	// HorizontalAccuracy Радиус неопределённости геопозиции в метрах; 0-1500.
	HorizontalAccuracy float64 `json:"horizontal_accuracy,omitempty"`
	// LivePeriod Период в секундах, в течение которого можно обновлять геопозицию; должен быть от 60 до 86400 или 0x7FFFFFFF для геопозиций в реальном времени, которые можно.
	LivePeriod int64 `json:"live_period,omitempty"`
	// Heading Для живых геопозиций — направление движения пользователя в градусах. Должно быть от 1 до 360, если указано.
	Heading int64 `json:"heading,omitempty"`
	// ProximityAlertRadius Для живых геопозиций — максимальное расстояние для оповещений о приближении другого участника чата, в метрах. Должно быть от 1 до 100000, если указано.
	ProximityAlertRadius int64 `json:"proximity_alert_radius,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо геопозиции.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
	// ThumbnailURL URL миниатюры для результата.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// ThumbnailWidth Ширина миниатюры.
	ThumbnailWidth int32 `json:"thumbnail_width,omitempty"`
	// ThumbnailHeight Высота миниатюры.
	ThumbnailHeight int32 `json:"thumbnail_height,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultLocation с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrLocation *InlineQueryResultLocation) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultLocation: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultLocationAlias InlineQueryResultLocation
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultLocationAlias
		}{inlineQueryResultLocationAlias: (*inlineQueryResultLocationAlias)(iqrLocation)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrLocation.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultVenue Представляет место проведения. По умолчанию место проведения будет отправлено пользователем. В качестве альтернативы вы можете использовать.
type InlineQueryResultVenue struct {
	// Type Тип результата, должен быть venue.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// Latitude Широта местоположения места проведения в градусах.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота местоположения места проведения в градусах.
	Longitude float64 `json:"longitude"`
	// Title Название места проведения.
	Title string `json:"title"`
	// Address Адрес места проведения.
	Address string `json:"address"`
	// FoursquareID Идентификатор места проведения в Foursquare, если известен.
	FoursquareID string `json:"foursquare_id,omitempty"`
	// FoursquareType Тип места проведения в Foursquare, если известен. (Например, “arts_entertainment/default”, “arts_entertainment/aquarium” или “food/icecream”.).
	FoursquareType string `json:"foursquare_type,omitempty"`
	// GooglePlaceID Идентификатор места проведения в Google Places.
	GooglePlaceID string `json:"google_place_id,omitempty"`
	// GooglePlaceType Тип места проведения в Google Places. (См. поддерживаемые типы.).
	GooglePlaceType string `json:"google_place_type,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо места проведения.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
	// ThumbnailURL URL миниатюры для результата.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// ThumbnailWidth Ширина миниатюры.
	ThumbnailWidth int32 `json:"thumbnail_width,omitempty"`
	// ThumbnailHeight Высота миниатюры.
	ThumbnailHeight int32 `json:"thumbnail_height,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultVenue с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrVenue *InlineQueryResultVenue) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultVenue: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultVenueAlias InlineQueryResultVenue
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultVenueAlias
		}{inlineQueryResultVenueAlias: (*inlineQueryResultVenueAlias)(iqrVenue)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrVenue.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultContact Представляет контакт с номером телефона. По умолчанию этот контакт будет отправлен пользователем. В качестве альтернативы вы можете использовать.
type InlineQueryResultContact struct {
	// Type Тип результата, должно быть contact.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// PhoneNumber Номер телефона контакта.
	PhoneNumber string `json:"phone_number"`
	// FirstName Имя контакта.
	FirstName string `json:"first_name"`
	// LastName Фамилия контакта.
	LastName string `json:"last_name,omitempty"`
	// Vcard Дополнительные данные о контакте в форме vCard , 0–2048 байт.
	Vcard string `json:"vcard,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо контакта.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
	// ThumbnailURL URL миниатюры для результата.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// ThumbnailWidth Ширина миниатюры.
	ThumbnailWidth int32 `json:"thumbnail_width,omitempty"`
	// ThumbnailHeight Высота миниатюры.
	ThumbnailHeight int32 `json:"thumbnail_height,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultContact с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrContact *InlineQueryResultContact) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultContact: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultContactAlias InlineQueryResultContact
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultContactAlias
		}{inlineQueryResultContactAlias: (*inlineQueryResultContactAlias)(iqrContact)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrContact.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultGame Представляет игру Game.
type InlineQueryResultGame struct {
	// Type Тип результата, должен быть game.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// GameShortName Краткое название игры.
	GameShortName string `json:"game_short_name"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// InlineQueryResultCachedPhoto Представляет ссылку на фото, хранящееся на серверах Telegram. По умолчанию это фото будет отправлено пользователем с необязательной подписью. В качестве.
type InlineQueryResultCachedPhoto struct {
	// Type Тип результата, должен быть photo.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// PhotoFileID Корректный идентификатор фотографии.
	PhotoFileID string `json:"photo_file_id"`
	// Title Заголовок результата.
	Title string `json:"title,omitempty"`
	// Description Краткое описание результата.
	Description string `json:"description,omitempty"`
	// Caption Подпись фотографии для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи фото. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо фотографии.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultCachedPhoto с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrcPhoto *InlineQueryResultCachedPhoto) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultCachedPhoto: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultCachedPhotoAlias InlineQueryResultCachedPhoto
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultCachedPhotoAlias
		}{inlineQueryResultCachedPhotoAlias: (*inlineQueryResultCachedPhotoAlias)(iqrcPhoto)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrcPhoto.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultCachedGif Представляет ссылку на анимированный GIF-файл, хранящийся на серверах Telegram. По умолчанию этот анимированный GIF-файл будет отправлен пользователем с.
type InlineQueryResultCachedGif struct {
	// Type Тип результата, должен быть gif.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// GifFileID Корректный идентификатор файла GIF.
	GifFileID string `json:"gif_file_id"`
	// Title Заголовок результата.
	Title string `json:"title,omitempty"`
	// Caption Подпись GIF-файла для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо GIF-анимации.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultCachedGif с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrcGif *InlineQueryResultCachedGif) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultCachedGif: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultCachedGifAlias InlineQueryResultCachedGif
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultCachedGifAlias
		}{inlineQueryResultCachedGifAlias: (*inlineQueryResultCachedGifAlias)(iqrcGif)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrcGif.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultCachedMpeg4Gif Представляет ссылку на видеоанимацию (видео H.264/MPEG-4 AVC без звука), хранящуюся на серверах Telegram. По умолчанию этот анимированный файл MPEG-4 будет.
type InlineQueryResultCachedMpeg4Gif struct {
	// Type Тип результата, должен быть mpeg4_gif.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// Mpeg4FileID Корректный идентификатор файла MPEG4.
	Mpeg4FileID string `json:"mpeg4_file_id"`
	// Title Заголовок результата.
	Title string `json:"title,omitempty"`
	// Caption Подпись файла MPEG-4 для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо видеоанимации.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultCachedMpeg4Gif с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrcmGif *InlineQueryResultCachedMpeg4Gif) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultCachedMpeg4Gif: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultCachedMpeg4GifAlias InlineQueryResultCachedMpeg4Gif
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultCachedMpeg4GifAlias
		}{inlineQueryResultCachedMpeg4GifAlias: (*inlineQueryResultCachedMpeg4GifAlias)(iqrcmGif)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrcmGif.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultCachedSticker Представляет ссылку на стикер, хранящийся на серверах Telegram. По умолчанию этот стикер будет отправлен пользователем. В качестве альтернативы вы можете.
type InlineQueryResultCachedSticker struct {
	// Type Тип результата, должен быть sticker.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// StickerFileID Корректный идентификатор стикера.
	StickerFileID string `json:"sticker_file_id"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо стикера.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultCachedSticker с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrcSticker *InlineQueryResultCachedSticker) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultCachedSticker: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultCachedStickerAlias InlineQueryResultCachedSticker
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultCachedStickerAlias
		}{inlineQueryResultCachedStickerAlias: (*inlineQueryResultCachedStickerAlias)(iqrcSticker)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrcSticker.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultCachedDocument Представляет ссылку на файл, хранящийся на серверах Telegram. По умолчанию этот файл будет отправлен пользователем с необязательной подписью. В качестве.
type InlineQueryResultCachedDocument struct {
	// Type Тип результата, должно быть document.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// Title Заголовок результата.
	Title string `json:"title"`
	// DocumentFileID Корректный идентификатор файла.
	DocumentFileID string `json:"document_file_id"`
	// Description Краткое описание результата.
	Description string `json:"description,omitempty"`
	// Caption Подпись документа для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи документа. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо файла.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultCachedDocument с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrcDocument *InlineQueryResultCachedDocument) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultCachedDocument: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultCachedDocumentAlias InlineQueryResultCachedDocument
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultCachedDocumentAlias
		}{inlineQueryResultCachedDocumentAlias: (*inlineQueryResultCachedDocumentAlias)(iqrcDocument)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrcDocument.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultCachedVideo Представляет ссылку на видеофайл, хранящийся на серверах Telegram. По умолчанию этот видеофайл будет отправлен пользователем с необязательной подписью. В.
type InlineQueryResultCachedVideo struct {
	// Type Тип результата, должен быть video.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// VideoFileID Корректный идентификатор видеофайла.
	VideoFileID string `json:"video_file_id"`
	// Title Заголовок результата.
	Title string `json:"title"`
	// Description Краткое описание результата.
	Description string `json:"description,omitempty"`
	// Caption Подпись видео для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи к видео. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо видео.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultCachedVideo с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrcVideo *InlineQueryResultCachedVideo) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultCachedVideo: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultCachedVideoAlias InlineQueryResultCachedVideo
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultCachedVideoAlias
		}{inlineQueryResultCachedVideoAlias: (*inlineQueryResultCachedVideoAlias)(iqrcVideo)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrcVideo.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultCachedVoice Представляет ссылку на голосовое сообщение, хранящееся на серверах Telegram. По умолчанию это голосовое сообщение будет отправлено пользователем. В качестве.
type InlineQueryResultCachedVoice struct {
	// Type Тип результата, должен быть voice.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// VoiceFileID Корректный идентификатор голосового сообщения.
	VoiceFileID string `json:"voice_file_id"`
	// Title Название голосового сообщения.
	Title string `json:"title"`
	// Caption Подпись, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи к голосовому сообщению. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо голосового сообщения.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultCachedVoice с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrcVoice *InlineQueryResultCachedVoice) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultCachedVoice: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultCachedVoiceAlias InlineQueryResultCachedVoice
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultCachedVoiceAlias
		}{inlineQueryResultCachedVoiceAlias: (*inlineQueryResultCachedVoiceAlias)(iqrcVoice)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrcVoice.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InlineQueryResultCachedAudio Представляет ссылку на аудиофайл MP3, хранящийся на серверах Telegram. По умолчанию этот аудиофайл будет отправлен пользователем. В качестве альтернативы вы.
type InlineQueryResultCachedAudio struct {
	// Type Тип результата, должно быть audio.
	Type string `json:"type"`
	// ID Уникальный идентификатор этого результата, 1-64 байт.
	ID string `json:"id"`
	// AudioFileID Корректный идентификатор аудиофайла.
	AudioFileID string `json:"audio_file_id"`
	// Caption Подпись, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи аудио. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению.
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	// InputMessageContent Содержание сообщения для отправки вместо аудио.
	InputMessageContent InputMessageContent `json:"input_message_content,omitempty"`
}

// UnmarshalJSON Десериализация объекта InlineQueryResultCachedAudio с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (iqrcAudio *InlineQueryResultCachedAudio) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InlineQueryResultCachedAudio: не удалось разобрать union-поле %s: %v."
	type inlineQueryResultCachedAudioAlias InlineQueryResultCachedAudio
	var (
		aux = struct {
			InputMessageContent json.RawMessage `json:"input_message_content"`
			*inlineQueryResultCachedAudioAlias
		}{inlineQueryResultCachedAudioAlias: (*inlineQueryResultCachedAudioAlias)(iqrcAudio)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.InputMessageContent) > 0 {
		if iqrcAudio.InputMessageContent, err = unmarshalInputMessageContent(aux.InputMessageContent); err != nil {
			err = fmt.Errorf(errTemplate, "input_message_content", err)
			return
		}
	}
	return
}

// InputTextMessageContent Представляет содержимое текстового сообщения для отправки в результате встроенного запроса.
type InputTextMessageContent struct {
	// MessageText Текст отправляемого сообщения, 1-4096 символов.
	MessageText string `json:"message_text"`
	// ParseMode Режим разбора сущностей в тексте сообщения. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// Entities Список специальных сущностей в тексте сообщения, которые можно указать вместо parse_mode.
	Entities []MessageEntity `json:"entities,omitempty"`
	// LinkPreviewOptions Параметры генерации предпросмотра ссылок для сообщения.
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
}

// InputRichMessageContent Представляет содержимое расширенного сообщения для отправки в результате встроенного запроса.
type InputRichMessageContent struct {
	// RichMessage Сообщение для отправки. В сообщении можно использовать только ранее загруженные файлы.
	RichMessage InputRichMessage `json:"rich_message"`
}

// InputLocationMessageContent Представляет содержимое сообщения с геопозицией для отправки в результате встроенного запроса.
type InputLocationMessageContent struct {
	// Latitude Широта местоположения в градусах.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота местоположения в градусах.
	Longitude float64 `json:"longitude"`
	// HorizontalAccuracy Радиус неопределённости геопозиции в метрах; 0-1500.
	HorizontalAccuracy float64 `json:"horizontal_accuracy,omitempty"`
	// LivePeriod Период в секундах, в течение которого можно обновлять геопозицию; должен быть от 60 до 86400 или 0x7FFFFFFF для геопозиций в реальном времени, которые можно.
	LivePeriod int64 `json:"live_period,omitempty"`
	// Heading Для живых геопозиций — направление движения пользователя в градусах. Должно быть от 1 до 360, если указано.
	Heading int64 `json:"heading,omitempty"`
	// ProximityAlertRadius Для живых геопозиций — максимальное расстояние для оповещений о приближении другого участника чата, в метрах. Должно быть от 1 до 100000, если указано.
	ProximityAlertRadius int64 `json:"proximity_alert_radius,omitempty"`
}

// InputVenueMessageContent Представляет содержимое сообщения с местом проведения для отправки в результате встроенного запроса.
type InputVenueMessageContent struct {
	// Latitude Широта места проведения в градусах.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота места проведения в градусах.
	Longitude float64 `json:"longitude"`
	// Title Название места проведения.
	Title string `json:"title"`
	// Address Адрес места проведения.
	Address string `json:"address"`
	// FoursquareID Идентификатор места проведения в Foursquare, если известен.
	FoursquareID string `json:"foursquare_id,omitempty"`
	// FoursquareType Тип места проведения в Foursquare, если известен. (Например, “arts_entertainment/default”, “arts_entertainment/aquarium” или “food/icecream”.).
	FoursquareType string `json:"foursquare_type,omitempty"`
	// GooglePlaceID Идентификатор места проведения в Google Places.
	GooglePlaceID string `json:"google_place_id,omitempty"`
	// GooglePlaceType Тип места проведения в Google Places. (См. поддерживаемые типы.).
	GooglePlaceType string `json:"google_place_type,omitempty"`
}

// InputContactMessageContent Представляет содержимое сообщения с контактом для отправки в результате встроенного запроса.
type InputContactMessageContent struct {
	// PhoneNumber Номер телефона контакта.
	PhoneNumber string `json:"phone_number"`
	// FirstName Имя контакта.
	FirstName string `json:"first_name"`
	// LastName Фамилия контакта.
	LastName string `json:"last_name,omitempty"`
	// Vcard Дополнительные данные о контакте в форме vCard , 0–2048 байт.
	Vcard string `json:"vcard,omitempty"`
}

// InputInvoiceMessageContent Представляет содержимое сообщения со счётом для отправки в результате встроенного запроса.
type InputInvoiceMessageContent struct {
	// Title Название товара, 1-32 символов.
	Title string `json:"title"`
	// Description Описание товара, 1-255 символов.
	Description string `json:"description"`
	// Payload Определённая ботом полезная нагрузка счёта, 1–128 байт. Не будет показана пользователю; используйте её для внутренних процессов.
	Payload string `json:"payload"`
	// ProviderToken Токен платёжного провайдера, полученный через @BotFather. Передайте пустую строку для платежей в Telegram Stars.
	ProviderToken string `json:"provider_token,omitempty"`
	// Currency Трёхбуквенный код валюты ISO 4217, подробнее о валютах см. currencies . Передавайте «XTR» для платежей в Telegram Stars .
	Currency string `json:"currency"`
	// Prices Детализация цены, сериализованный в JSON список компонентов (например, цена товара, налог, скидка, стоимость доставки, налог на доставку, бонус и т.д.). Должен.
	Prices []LabeledPrice `json:"prices"`
	// MaxTipAmount Максимальная принимаемая сумма чаевых в наименьших единицах валюты (целое число, не float/double). Например, для максимальных чаевых `US$ 1.45 `передайте.
	MaxTipAmount int64 `json:"max_tip_amount,omitempty"`
	// SuggestedTipAmounts Сериализованный в JSON Array предлагаемых сумм чаевых в наименьших единицах валюты (целое число, не float/double). Можно указать не более 4 предлагаемых сумм.
	SuggestedTipAmounts []int64 `json:"suggested_tip_amounts,omitempty"`
	// ProviderData Сериализованный в JSON объект с данными о счёте, которые будут переданы платёжному провайдеру. Подробное описание обязательных полей должен предоставить.
	ProviderData string `json:"provider_data,omitempty"`
	// PhotoURL URL фотографии товара для счёта. Может быть фотографией товара или маркетинговым изображением услуги.
	PhotoURL string `json:"photo_url,omitempty"`
	// PhotoSize Размер фото в байтах.
	PhotoSize int64 `json:"photo_size,omitempty"`
	// PhotoWidth Ширина фото.
	PhotoWidth int32 `json:"photo_width,omitempty"`
	// PhotoHeight Высота фото.
	PhotoHeight int32 `json:"photo_height,omitempty"`
	// NeedName Передайте Истина, если для завершения заказа требуется полное имя пользователя. Игнорируется для платежей в Telegram Stars.
	NeedName bool `json:"need_name,omitempty"`
	// NeedPhoneNumber Передайте Истина, если для завершения заказа требуется номер телефона пользователя. Игнорируется для платежей в Telegram Stars.
	NeedPhoneNumber bool `json:"need_phone_number,omitempty"`
	// NeedEmail Передайте Истина, если для завершения заказа требуется адрес электронной почты пользователя. Игнорируется для платежей в Telegram Stars.
	NeedEmail bool `json:"need_email,omitempty"`
	// NeedShippingAddress Передайте Истина, если для завершения заказа требуется адрес доставки пользователя. Игнорируется для платежей в Telegram Stars.
	NeedShippingAddress bool `json:"need_shipping_address,omitempty"`
	// SendPhoneNumberToProvider Передайте Истина, если номер телефона пользователя нужно отправить провайдеру. Игнорируется для платежей в Telegram Stars.
	SendPhoneNumberToProvider bool `json:"send_phone_number_to_provider,omitempty"`
	// SendEmailToProvider Передайте Истина, если адрес электронной почты пользователя нужно отправить провайдеру. Игнорируется для платежей в Telegram Stars.
	SendEmailToProvider bool `json:"send_email_to_provider,omitempty"`
	// IsFlexible Передайте Истина, если итоговая цена зависит от способа доставки. Игнорируется для платежей в Telegram Stars.
	IsFlexible bool `json:"is_flexible,omitempty"`
}

// InputWidgetMessageContent Представляет содержимое сообщения с HTML-виджетом для отправки в результате встроенного запроса. В настоящее время виджеты нельзя отправлять в ответ на.
type InputWidgetMessageContent struct {
	// HTML HTML-код виджета, 1–32768 байт. После сжатия zlib с максимальным уровнем сжатия код не должен превышать 4096 байт.
	HTML string `json:"html"`
	// Width Ширина виджета в логических пикселях; не указывается, если виджет должен занимать всю ширину пузыря сообщения. Приложение ограничивает ширину диапазоном от 200.
	Width int32 `json:"width,omitempty"`
	// Height Высота виджета в логических пикселях; не указывайте, если высота виджета не фиксирована. Приложение ограничивает высоту диапазоном 50–600.
	Height int32 `json:"height,omitempty"`
	// PublicData Публичные данные виджета, 0-1024 байта, которые будут доступны везде, где показывается виджет. Если виджет общий, все сообщения с ним будут иметь одинаковые.
	PublicData string `json:"public_data,omitempty"`
	// ChatData Данные виджета, относящиеся к сообщению, 0–1024 байта.
	ChatData string `json:"chat_data,omitempty"`
	// Caption Подпись виджета, 0–1024 символа после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи виджета. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над виджетом.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// AllowQueries Передайте Истина, чтобы разрешить виджету отправлять запросы боту.
	AllowQueries bool `json:"allow_queries,omitempty"`
	// IsShared Передайте Истина, чтобы создать общий виджет. Каждое сообщение, отправленное из результата, создаёт отдельный общий виджет, идентификатор которого бот получает.
	IsShared bool `json:"is_shared,omitempty"`
}

// InputSharedWidgetMessageContent Представляет содержимое сообщения с общим виджетом для отправки в результате встроенного запроса. В настоящее время виджеты нельзя отправлять в ответ на.
type InputSharedWidgetMessageContent struct {
	// WidgetID Уникальный идентификатор общего виджета, созданного ботом.
	WidgetID string `json:"widget_id"`
	// ChatData Данные виджета, относящиеся к сообщению, 0–1024 байта.
	ChatData string `json:"chat_data,omitempty"`
	// Caption Подпись виджета, 0–1024 символа после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи виджета. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над виджетом.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
}

// ChosenInlineResult Представляет результат встроенного запроса, выбранный пользователем и отправленный его собеседнику в чате.
type ChosenInlineResult struct {
	// ResultID Уникальный идентификатор выбранного результата.
	ResultID string `json:"result_id"`
	// From Пользователь, выбравший результат.
	From User `json:"from"`
	// Location Геопозиция отправителя, только для ботов, включивших запрос геопозиции пользователя через @BotFather или с помощью параметра needs_inline_query_location метода.
	Location *Location `json:"location,omitempty"`
	// InlineMessageID Идентификатор отправленного встроенного сообщения. Доступно только если к сообщению прикреплена встроенная клавиатура. Также будет получено в запросах.
	InlineMessageID string `json:"inline_message_id,omitempty"`
	// Query Запрос, использованный для получения результата.
	Query string `json:"query"`
}

// PreparedInlineMessage Описывает встроенное сообщение, которое должен отправить пользователь мини-приложения.
type PreparedInlineMessage struct {
	// ID Уникальный идентификатор подготовленного сообщения.
	ID string `json:"id"`
	// ExpirationDate Дата истечения срока действия подготовленного сообщения, в Unix-времени. Истёкшие подготовленные сообщения больше нельзя использовать.
	ExpirationDate int64 `json:"expiration_date"`
}
