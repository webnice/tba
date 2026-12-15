package types

import (
	"encoding/json"
	"fmt"
)

// PhotoSize Этот объект представляет один размер фотографии или миниатюры файла / стикера.
type PhotoSize struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// Width Ширина фото.
	Width int32 `json:"width"`
	// Height Высота фото.
	Height int32 `json:"height"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
}

// Animation Этот объект представляет анимационный файл (GIF или видео H.264/MPEG-4 AVC без звука).
type Animation struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// Width Ширина видео, указанная отправителем.
	Width int32 `json:"width"`
	// Height Высота видео, указанная отправителем.
	Height int32 `json:"height"`
	// Duration Длительность видео в секундах, заданная отправителем.
	Duration int32 `json:"duration"`
	// Thumbnail Миниатюра анимации, заданная отправителем.
	Thumbnail PhotoSize `json:"thumbnail,omitempty"`
	// FileName Исходное имя файла анимации, заданное отправителем.
	FileName string `json:"file_name,omitempty"`
	// MimeType MIME-тип файла, указанный отправителем.
	MimeType string `json:"mime_type,omitempty"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
}

// Audio Этот объект представляет аудиофайл, который клиенты Telegram должны обрабатывать как музыку.
type Audio struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// Duration Длительность аудио в секундах, заданная отправителем.
	Duration int32 `json:"duration"`
	// Performer Исполнитель аудиозаписи, как указано отправителем или тегами аудиозаписи.
	Performer string `json:"performer,omitempty"`
	// Title Название аудиофайла, указанное отправителем или в тегах аудиофайла.
	Title string `json:"title,omitempty"`
	// FileName Исходное имя файла, заданное отправителем.
	FileName string `json:"file_name,omitempty"`
	// MimeType MIME-тип файла, указанный отправителем.
	MimeType string `json:"mime_type,omitempty"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
	// Thumbnail Миниатюра обложки альбома, к которому относится музыкальный файл.
	Thumbnail PhotoSize `json:"thumbnail,omitempty"`
}

// Document Этот объект представляет обычный файл.
type Document struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// Thumbnail Миниатюра документа, заданная отправителем.
	Thumbnail PhotoSize `json:"thumbnail,omitempty"`
	// FileName Исходное имя файла, заданное отправителем.
	FileName string `json:"file_name,omitempty"`
	// MimeType MIME-тип файла, указанный отправителем.
	MimeType string `json:"mime_type,omitempty"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
}

// LivePhoto Этот объект представляет живое фото.
type LivePhoto struct {
	// Photo Доступные размеры соответствующей статичной фотографии.
	Photo []PhotoSize `json:"photo,omitempty"`
	// FileID Идентификатор видеофайла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор видеофайла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// Width Ширина видео, указанная отправителем.
	Width int32 `json:"width"`
	// Height Высота видео, указанная отправителем.
	Height int32 `json:"height"`
	// Duration Длительность видео в секундах, заданная отправителем.
	Duration int32 `json:"duration"`
	// MimeType MIME-тип файла, указанный отправителем.
	MimeType string `json:"mime_type,omitempty"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
}

// Story Этот объект представляет историю.
type Story struct {
	// Chat Чат, опубликовавший историю.
	Chat Chat `json:"chat"`
	// ID Уникальный идентификатор истории в чате.
	ID int64 `json:"id"`
}

// VideoQuality Этот объект представляет видеофайл определённого качества.
type VideoQuality struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// Width Ширина видео.
	Width int32 `json:"width"`
	// Height Высота видео.
	Height int32 `json:"height"`
	// Codec Кодек, использованный для кодирования видео, например “h264”, “h265” или “av01”.
	Codec string `json:"codec"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
}

// Video Этот объект представляет видеофайл.
type Video struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// Width Ширина видео, указанная отправителем.
	Width int32 `json:"width"`
	// Height Высота видео, указанная отправителем.
	Height int32 `json:"height"`
	// Duration Длительность видео в секундах, заданная отправителем.
	Duration int32 `json:"duration"`
	// Thumbnail Миниатюра видео.
	Thumbnail PhotoSize `json:"thumbnail,omitempty"`
	// Cover Доступные размеры обложки видео в сообщении.
	Cover []PhotoSize `json:"cover,omitempty"`
	// StartTimestamp Метка времени в секундах, с которой видео будет воспроизводиться в сообщении.
	StartTimestamp int64 `json:"start_timestamp,omitempty"`
	// Qualities Список доступных качеств видео.
	Qualities []VideoQuality `json:"qualities,omitempty"`
	// FileName Исходное имя файла, заданное отправителем.
	FileName string `json:"file_name,omitempty"`
	// MimeType MIME-тип файла, указанный отправителем.
	MimeType string `json:"mime_type,omitempty"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
}

// VideoNote Этот объект представляет видеосообщение.
type VideoNote struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// Length Ширина и высота видео (диаметр видеосообщения), указанные отправителем.
	Length int64 `json:"length"`
	// Duration Длительность видео в секундах, заданная отправителем.
	Duration int32 `json:"duration"`
	// Thumbnail Миниатюра видео.
	Thumbnail PhotoSize `json:"thumbnail,omitempty"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
}

// Voice Этот объект представляет голосовое сообщение.
type Voice struct {
	// FileID Идентификатор этого файла, который можно использовать для скачивания или повторного использования файла.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор этого файла, который должен оставаться одинаковым со временем и для разных ботов.
	FileUniqueID string `json:"file_unique_id"`
	// Duration Длительность аудио в секундах, заданная отправителем.
	Duration int32 `json:"duration"`
	// MimeType MIME-тип файла, указанный отправителем.
	MimeType string `json:"mime_type,omitempty"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
}

// PaidMediaInfo Описывает платные медиа, добавленные к сообщению.
type PaidMediaInfo struct {
	// StarCount Число Telegram Stars, которое нужно заплатить за доступ к медиа.
	StarCount int64 `json:"star_count"`
	// PaidMedia Информация о платном медиа.
	PaidMedia []PaidMedia `json:"paid_media"`
}

// UnmarshalJSON Десериализация объекта PaidMediaInfo с union-полями.
func (pmi *PaidMediaInfo) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "PaidMediaInfo: не удалось разобрать union-поле %s: %v."
	type paidMediaInfoAlias PaidMediaInfo
	var (
		aux = struct {
			PaidMedia []json.RawMessage `json:"paid_media"`
			*paidMediaInfoAlias
		}{paidMediaInfoAlias: (*paidMediaInfoAlias)(pmi)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.PaidMedia) > 0 {
		pmi.PaidMedia = make([]PaidMedia, 0, len(aux.PaidMedia))
		for _, raw := range aux.PaidMedia {
			var item PaidMedia
			if item, err = unmarshalPaidMedia(raw); err != nil {
				err = fmt.Errorf(errTemplate, "paid_media", err)
				return
			}
			pmi.PaidMedia = append(pmi.PaidMedia, item)
		}
	}
	return
}

// PaidMediaLivePhoto Платное медиа — живое фото.
type PaidMediaLivePhoto struct {
	// Type Тип платного медиа, всегда “live_photo”.
	Type string `json:"type"`
	// LivePhoto Фото.
	LivePhoto LivePhoto `json:"live_photo"`
}

// PaidMediaPhoto Платное медиа — фото.
type PaidMediaPhoto struct {
	// Type Тип платного медиа, всегда “photo”.
	Type string `json:"type"`
	// Photo Фото.
	Photo []PhotoSize `json:"photo"`
}

// PaidMediaPreview Платное медиа недоступно до оплаты.
type PaidMediaPreview struct {
	// Type Тип платного медиа, всегда “preview”.
	Type string `json:"type"`
	// Width Ширина медиа, указанная отправителем.
	Width int32 `json:"width,omitempty"`
	// Height Высота медиа, указанная отправителем.
	Height int32 `json:"height,omitempty"`
	// Duration Длительность медиа в секундах, заданная отправителем.
	Duration int32 `json:"duration,omitempty"`
}

// PaidMediaVideo Платное медиа — видео.
type PaidMediaVideo struct {
	// Type Тип платного медиа, всегда “video”.
	Type string `json:"type"`
	// Video Видео.
	Video Video `json:"video"`
}

// Contact Этот объект представляет телефонный контакт.
type Contact struct {
	// PhoneNumber Номер телефона контакта.
	PhoneNumber string `json:"phone_number"`
	// FirstName Имя контакта.
	FirstName string `json:"first_name"`
	// LastName Фамилия контакта.
	LastName string `json:"last_name,omitempty"`
	// UserID Идентификатор пользователя контакта в Telegram.
	UserID int64 `json:"user_id,omitempty"`
	// Vcard Дополнительные данные о контакте в форме vCard.
	Vcard string `json:"vcard,omitempty"`
}

// Dice Этот объект представляет анимированный эмодзи, отображающий случайное значение.
type Dice struct {
	// Emoji Эмодзи, на котором основана анимация броска игральной кости.
	Emoji string `json:"emoji"`
	// Value Значение игральной кости.
	Value int64 `json:"value"`
}

// PollMedia В любом заданном объекте может присутствовать не более одного необязательного поля.
type PollMedia struct {
	// Animation Медиа — анимация, информация об анимации.
	Animation Animation `json:"animation,omitempty"`
	// Audio Медиа — аудиофайл, информация о файле.
	Audio Audio `json:"audio,omitempty"`
	// Document Медиа — обычный файл, информация о файле.
	Document Document `json:"document,omitempty"`
	// Link HTTP-ссылка, прикреплённая к варианту опроса.
	Link Link `json:"link,omitempty"`
	// LivePhoto Медиа — живое фото, информация о живом фото.
	LivePhoto LivePhoto `json:"live_photo,omitempty"`
	// Location Медиа — общее местоположение, информация о местоположении.
	Location Location `json:"location,omitempty"`
	// Photo Медиа — фото, доступные размеры фото.
	Photo []PhotoSize `json:"photo,omitempty"`
	// Sticker Медиа — стикер, информация о стикере.
	Sticker Sticker `json:"sticker,omitempty"`
	// Venue Медиа — место проведения, информация о месте проведения.
	Venue Venue `json:"venue,omitempty"`
	// Video Медиа — видео, информация о видео.
	Video Video `json:"video,omitempty"`
}

// PollOption Этот объект содержит информацию об одном варианте ответа в опросе.
type PollOption struct {
	// PersistentID Уникальный идентификатор варианта, сохраняющийся при добавлении и удалении варианта.
	PersistentID string `json:"persistent_id"`
	// Text Текст варианта, 1-100 символов.
	Text string `json:"text"`
	// TextEntities Специальные сущности, которые встречаются в тексте варианта.
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
	// Media Медиа, добавленное в вариант опроса.
	Media PollMedia `json:"media,omitempty"`
	// VoterCount Количество пользователей, проголосовавших за этот вариант; может быть 0, если неизвестно.
	VoterCount int64 `json:"voter_count"`
	// AddedByUser Пользователь, добавивший вариант.
	AddedByUser User `json:"added_by_user,omitempty"`
	// AddedByChat Чат, добавивший вариант.
	AddedByChat Chat `json:"added_by_chat,omitempty"`
	// AdditionDate Момент времени (Unix timestamp), когда вариант был добавлен.
	AdditionDate int64 `json:"addition_date,omitempty"`
}

// Poll Этот объект содержит информацию об опросе.
type Poll struct {
	// ID Уникальный идентификатор опроса.
	ID string `json:"id"`
	// Question Вопрос опроса, 1-300 символов.
	Question string `json:"question"`
	// QuestionEntities Специальные сущности, которые встречаются в вопросе.
	QuestionEntities []MessageEntity `json:"question_entities,omitempty"`
	// Options Список вариантов опроса.
	Options []PollOption `json:"options"`
	// TotalVoterCount Общее количество пользователей, проголосовавших в опросе.
	TotalVoterCount int64 `json:"total_voter_count"`
	// IsClosed Истина, если опрос закрыт.
	IsClosed bool `json:"is_closed"`
	// IsAnonymous Истина, если опрос анонимный.
	IsAnonymous bool `json:"is_anonymous"`
	// Type Тип опроса, в настоящее время может быть “regular” или “quiz”.
	Type string `json:"type"`
	// AllowsMultipleAnswers Истина, если опрос позволяет несколько ответов.
	AllowsMultipleAnswers bool `json:"allows_multiple_answers"`
	// AllowsRevoting Истина, если опрос позволяет изменять выбранные варианты ответа.
	AllowsRevoting bool `json:"allows_revoting"`
	// MembersOnly Истина, если голосование ограничено пользователями, которые были участниками чата.
	MembersOnly bool `json:"members_only"`
	// CountryCodes Список двухбуквенных кодов стран ISO 3166-1 alpha-2, указывающих страны, из которых пользователи могут голосовать в опросе.
	CountryCodes []string `json:"country_codes,omitempty"`
	// CorrectOptionIDs Массив идентификаторов с нумерацией от 0 правильных вариантов ответа.
	CorrectOptionIDs []int64 `json:"correct_option_ids,omitempty"`
	// Explanation Текст, показываемый, когда пользователь выбирает неверный ответ или нажимает значок лампы в опросе-викторине, 0-200 символов.
	Explanation string `json:"explanation,omitempty"`
	// ExplanationEntities Специальные сущности, такие как имена пользователей, URL, команды бота и т. д., которые встречаются в пояснении.
	ExplanationEntities []MessageEntity `json:"explanation_entities,omitempty"`
	// ExplanationMedia Медиа, добавленное в пояснение викторины.
	ExplanationMedia PollMedia `json:"explanation_media,omitempty"`
	// OpenPeriod Длительность активности опроса в секундах после создания.
	OpenPeriod int64 `json:"open_period,omitempty"`
	// CloseDate Момент времени (Unix timestamp), когда опрос будет автоматически закрыт.
	CloseDate int64 `json:"close_date,omitempty"`
	// Description Описание опроса; только для опросов внутри объекта Message.
	Description string `json:"description,omitempty"`
	// DescriptionEntities Специальные сущности, такие как имена пользователей, URL, команды бота и т. д., которые встречаются в описании.
	DescriptionEntities []MessageEntity `json:"description_entities,omitempty"`
	// Media Медиа, добавленное в описание опроса; только для опросов внутри объекта Message.
	Media PollMedia `json:"media,omitempty"`
}

// Location Этот объект представляет точку на карте.
type Location struct {
	// Latitude Широта, указанная отправителем.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота, указанная отправителем.
	Longitude float64 `json:"longitude"`
	// HorizontalAccuracy Радиус неопределённости геопозиции в метрах; 0-1500.
	HorizontalAccuracy float64 `json:"horizontal_accuracy,omitempty"`
	// LivePeriod Время относительно даты отправки сообщения, в течение которого геопозицию можно обновлять; в секундах.
	LivePeriod int64 `json:"live_period,omitempty"`
	// Heading Направление движения пользователя в градусах; 1-360.
	Heading int64 `json:"heading,omitempty"`
	// ProximityAlertRadius Максимальное расстояние для оповещений о приближении другого участника чата в метрах.
	ProximityAlertRadius int64 `json:"proximity_alert_radius,omitempty"`
}

// Venue Этот объект представляет место проведения.
type Venue struct {
	// Location Геопозиция места проведения.
	Location Location `json:"location"`
	// Title Название места проведения.
	Title string `json:"title"`
	// Address Адрес места проведения.
	Address string `json:"address"`
	// FoursquareID Идентификатор места проведения в Foursquare.
	FoursquareID string `json:"foursquare_id,omitempty"`
	// FoursquareType Тип места проведения в Foursquare.
	FoursquareType string `json:"foursquare_type,omitempty"`
	// GooglePlaceID Идентификатор места проведения в Google Places.
	GooglePlaceID string `json:"google_place_id,omitempty"`
	// GooglePlaceType Тип места проведения в Google Places.
	GooglePlaceType string `json:"google_place_type,omitempty"`
}

// InputMediaAnimation Представляет файл анимации (GIF или видео H.264/MPEG-4 AVC без звука) для отправки.
type InputMediaAnimation struct {
	// Type Тип медиа, должно быть animation.
	Type string `json:"type"`
	// Media Файл для отправки. Передайте file_id, чтобы отправить файл, уже существующий на серверах.
	Media string `json:"media"`
	// Thumbnail Миниатюра отправленного файла; можно игнорировать, если генерация миниатюры для файла.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Caption Подпись анимации для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи анимации. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// Width Ширина анимации.
	Width int32 `json:"width,omitempty"`
	// Height Высота анимации.
	Height int32 `json:"height,omitempty"`
	// Duration Длительность анимации в секундах.
	Duration int32 `json:"duration,omitempty"`
	// HasSpoiler Передайте Истина, если анимацию нужно закрыть спойлер-анимацией.
	HasSpoiler bool `json:"has_spoiler,omitempty"`
}

// InputMediaAudio Представляет аудиофайл, рассматриваемый как музыка, для отправки.
type InputMediaAudio struct {
	// Type Тип медиа, должно быть audio.
	Type string `json:"type"`
	// Media Файл для отправки. Передайте file_id, чтобы отправить файл, уже существующий на серверах.
	Media string `json:"media"`
	// Thumbnail Миниатюра отправленного файла; можно игнорировать, если генерация миниатюры для файла.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Caption Подпись аудио для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи аудио. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// Duration Длительность аудио в секундах.
	Duration int32 `json:"duration,omitempty"`
	// Performer Исполнитель аудиозаписи.
	Performer string `json:"performer,omitempty"`
	// Title Название аудиофайла.
	Title string `json:"title,omitempty"`
}

// InputMediaDocument Представляет общий файл для отправки.
type InputMediaDocument struct {
	// Type Тип медиа, должно быть document.
	Type string `json:"type"`
	// Media Файл для отправки. Передайте file_id, чтобы отправить файл, уже существующий на серверах.
	Media string `json:"media"`
	// Thumbnail Миниатюра отправленного файла; можно игнорировать, если генерация миниатюры для файла.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Caption Подпись документа для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи документа. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// DisableContentTypeDetection Отключает автоматическое определение сервером типа содержимого файлов, загружаемых.
	DisableContentTypeDetection bool `json:"disable_content_type_detection,omitempty"`
}

// InputMediaLink Представляет HTTP-ссылку для отправки.
type InputMediaLink struct {
	// Type Тип медиа, должно быть link.
	Type string `json:"type"`
	// URL HTTP URL ссылки.
	URL string `json:"url"`
}

// InputMediaLivePhoto Представляет живое фото для отправки.
type InputMediaLivePhoto struct {
	// Type Тип медиа, должно быть live_photo.
	Type string `json:"type"`
	// Media Видео живого фото для отправки. Передайте file_id, чтобы отправить файл, существующий на.
	Media string `json:"media"`
	// Photo Статичное фото для отправки. Передайте file_id, чтобы отправить файл, существующий на.
	Photo string `json:"photo"`
	// Caption Подпись живого фото для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи живого фото. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler Передайте Истина, если живое фото нужно закрыть спойлер-анимацией.
	HasSpoiler bool `json:"has_spoiler,omitempty"`
}

// InputMediaLocation Представляет геопозицию для отправки.
type InputMediaLocation struct {
	// Type Тип медиа, должно быть location.
	Type string `json:"type"`
	// Latitude Широта местоположения.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота местоположения.
	Longitude float64 `json:"longitude"`
	// HorizontalAccuracy Радиус неопределённости геопозиции в метрах; 0-1500.
	HorizontalAccuracy float64 `json:"horizontal_accuracy,omitempty"`
}

// InputMediaPhoto Представляет фото для отправки.
type InputMediaPhoto struct {
	// Type Тип медиа, должно быть photo.
	Type string `json:"type"`
	// Media Файл для отправки. Передайте file_id, чтобы отправить файл, уже существующий на серверах.
	Media string `json:"media"`
	// Caption Подпись фотографии для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи фото. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// HasSpoiler Передайте Истина, если фото нужно закрыть спойлер-анимацией.
	HasSpoiler bool `json:"has_spoiler,omitempty"`
}

// InputMediaSticker Представляет файл стикера для отправки.
type InputMediaSticker struct {
	// Type Тип медиа, должно быть sticker.
	Type string `json:"type"`
	// Media Файл для отправки. Передайте file_id, чтобы отправить файл, уже существующий на серверах.
	Media string `json:"media"`
	// Emoji Эмодзи, связанный со стикером; только для только что загруженных стикеров.
	Emoji string `json:"emoji,omitempty"`
}

// InputMediaVenue Представляет место проведения для отправки.
type InputMediaVenue struct {
	// Type Тип медиа, должно быть venue.
	Type string `json:"type"`
	// Latitude Широта местоположения.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота местоположения.
	Longitude float64 `json:"longitude"`
	// Title Название места проведения.
	Title string `json:"title"`
	// Address Адрес места проведения.
	Address string `json:"address"`
	// FoursquareID Идентификатор места проведения в Foursquare.
	FoursquareID string `json:"foursquare_id,omitempty"`
	// FoursquareType Тип места проведения в Foursquare, если известен. (Например, “arts_entertainment/default”, “arts_entertainment/aquarium” или “food/icecream”.).
	FoursquareType string `json:"foursquare_type,omitempty"`
	// GooglePlaceID Идентификатор места проведения в Google Places.
	GooglePlaceID string `json:"google_place_id,omitempty"`
	// GooglePlaceType Тип места проведения в Google Places. (См. поддерживаемые типы.).
	GooglePlaceType string `json:"google_place_type,omitempty"`
}

// InputMediaVideo Представляет видео для отправки.
type InputMediaVideo struct {
	// Type Тип медиа, должно быть video.
	Type string `json:"type"`
	// Media Файл для отправки. Передайте file_id, чтобы отправить файл, уже существующий на серверах.
	Media string `json:"media"`
	// Thumbnail Миниатюра отправленного файла; можно игнорировать, если генерация миниатюры для файла.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Cover Обложка видео в сообщении. Передайте file_id, чтобы отправить файл, существующий на.
	Cover string `json:"cover,omitempty"`
	// StartTimestamp Начальная метка времени видео в сообщении.
	StartTimestamp int64 `json:"start_timestamp,omitempty"`
	// Caption Подпись видео для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи к видео. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Передайте Истина, если подпись должна показываться над медиа сообщения.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// Width Ширина видео.
	Width int32 `json:"width,omitempty"`
	// Height Высота видео.
	Height int32 `json:"height,omitempty"`
	// Duration Длительность видео в секундах.
	Duration int32 `json:"duration,omitempty"`
	// SupportsStreaming Передайте Истина, если загруженное видео подходит для потоковой передачи.
	SupportsStreaming bool `json:"supports_streaming,omitempty"`
	// HasSpoiler Передайте Истина, если видео нужно закрыть спойлер-анимацией.
	HasSpoiler bool `json:"has_spoiler,omitempty"`
}

// InputMediaVoiceNote Представляет файл голосового сообщения для отправки.
type InputMediaVoiceNote struct {
	// Type Тип медиа, должно быть voice_note.
	Type string `json:"type"`
	// Media Файл для отправки. Передайте file_id, чтобы отправить файл, уже существующий на серверах.
	Media string `json:"media"`
	// Caption Подпись голосового сообщения для отправки, 0–1024 символов после разбора сущностей.
	Caption string `json:"caption,omitempty"`
	// ParseMode Режим разбора сущностей в подписи к голосовому сообщению. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// CaptionEntities Список специальных сущностей в подписи, которые можно указать вместо parse_mode.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// Duration Длительность голосового сообщения в секундах.
	Duration int32 `json:"duration,omitempty"`
}

// Link Представляет HTTP-ссылку.
type Link struct {
	// URL URL ссылки.
	URL string `json:"url"`
}
