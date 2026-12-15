package types

import (
	"encoding/json"
	"fmt"
)

// GiftBackground Этот объект описывает фон подарка.
type GiftBackground struct {
	// CenterColor Центральный цвет фона в формате RGB.
	CenterColor int64 `json:"center_color"`
	// EdgeColor Цвет краёв фона в формате RGB.
	EdgeColor int64 `json:"edge_color"`
	// TextColor Цвет текста фона в формате RGB.
	TextColor int64 `json:"text_color"`
}

// Gift Этот объект представляет подарок, который может отправить бот.
type Gift struct {
	// ID Уникальный идентификатор подарка.
	ID string `json:"id"`
	// Sticker Стикер, представляющий подарок.
	Sticker Sticker `json:"sticker"`
	// StarCount Число Telegram Stars, которое нужно заплатить, чтобы отправить стикер.
	StarCount int64 `json:"star_count"`
	// UpgradeStarCount Число Telegram Stars, которое нужно заплатить, чтобы улучшить подарок до уникального.
	UpgradeStarCount int64 `json:"upgrade_star_count,omitempty"`
	// IsPremium Истина, если подарок может быть куплен только подписчиками Telegram Premium.
	IsPremium bool `json:"is_premium,omitempty"`
	// HasColors Истина, если подарок может быть использован (после улучшения) для настройки внешнего вида пользователя.
	HasColors bool `json:"has_colors,omitempty"`
	// TotalCount Общее число подарков этого типа, которые могут отправить все пользователи; только для ограниченных подарков.
	TotalCount int64 `json:"total_count,omitempty"`
	// RemainingCount Число оставшихся подарков этого типа, которые могут отправить все пользователи; только для ограниченных подарков.
	RemainingCount int64 `json:"remaining_count,omitempty"`
	// PersonalTotalCount Общее число подарков этого типа, которые может отправить бот; только для ограниченных подарков.
	PersonalTotalCount int64 `json:"personal_total_count,omitempty"`
	// PersonalRemainingCount Число оставшихся подарков этого типа, которые может отправить бот; только для ограниченных подарков.
	PersonalRemainingCount int64 `json:"personal_remaining_count,omitempty"`
	// Background Фон подарка.
	Background GiftBackground `json:"background,omitempty"`
	// UniqueGiftVariantCount Общее число различных уникальных подарков, которые можно получить при улучшении подарка.
	UniqueGiftVariantCount int64 `json:"unique_gift_variant_count,omitempty"`
	// PublisherChat Информация о чате, опубликовавшем подарок.
	PublisherChat Chat `json:"publisher_chat,omitempty"`
}

// Gifts Этот объект представляет список подарков.
type Gifts struct {
	// Gifts Список подарков.
	Gifts []Gift `json:"gifts"`
}

// UniqueGiftModel Этот объект описывает модель уникального подарка.
type UniqueGiftModel struct {
	// Name Имя модели.
	Name string `json:"name"`
	// Sticker Стикер, представляющий уникальный подарок.
	Sticker Sticker `json:"sticker"`
	// RarityPerMille Число уникальных подарков, получающих эту модель, на каждые 1000 улучшений подарков. Всегда 0 для созданных подарков.
	RarityPerMille int64 `json:"rarity_per_mille"`
	// Rarity Редкость модели, если это созданная модель. В настоящее время может быть “uncommon”, “rare”, “epic” или “legendary”.
	Rarity string `json:"rarity,omitempty"`
}

// UniqueGiftSymbol Этот объект описывает символ, отображаемый на узоре уникального подарка.
type UniqueGiftSymbol struct {
	// Name Имя символа.
	Name string `json:"name"`
	// Sticker Стикер, представляющий уникальный подарок.
	Sticker Sticker `json:"sticker"`
	// RarityPerMille Число уникальных подарков, получающих этот символ, на каждые 1000 улучшенных подарков.
	RarityPerMille int64 `json:"rarity_per_mille"`
}

// UniqueGiftBackdropColors Этот объект описывает цвета фона уникального подарка.
type UniqueGiftBackdropColors struct {
	// CenterColor Цвет в центре фона в формате RGB.
	CenterColor int64 `json:"center_color"`
	// EdgeColor Цвет по краям фона в формате RGB.
	EdgeColor int64 `json:"edge_color"`
	// SymbolColor Цвет, применяемый к символу, в формате RGB.
	SymbolColor int64 `json:"symbol_color"`
	// TextColor Цвет текста на фоне в формате RGB.
	TextColor int64 `json:"text_color"`
}

// UniqueGiftBackdrop Этот объект описывает фон уникального подарка.
type UniqueGiftBackdrop struct {
	// Name Имя фона.
	Name string `json:"name"`
	// Colors Цвета фона.
	Colors UniqueGiftBackdropColors `json:"colors"`
	// RarityPerMille Число уникальных подарков, получающих этот фон, на каждые 1000 улучшенных подарков.
	RarityPerMille int64 `json:"rarity_per_mille"`
}

// UniqueGiftColors Этот объект содержит информацию о цветовой схеме имени пользователя, ответов на сообщения и предпросмотров ссылок на основе уникального подарка.
type UniqueGiftColors struct {
	// ModelCustomEmojiID Идентификатор пользовательского эмодзи модели уникального подарка.
	ModelCustomEmojiID string `json:"model_custom_emoji_id"`
	// SymbolCustomEmojiID Идентификатор пользовательского эмодзи символа уникального подарка.
	SymbolCustomEmojiID string `json:"symbol_custom_emoji_id"`
	// LightThemeMainColor Основной цвет, используемый в светлых темах; формат RGB.
	LightThemeMainColor int64 `json:"light_theme_main_color"`
	// LightThemeOtherColors Список из 1–3 дополнительных цветов, используемых в светлых темах; формат RGB.
	LightThemeOtherColors []int64 `json:"light_theme_other_colors"`
	// DarkThemeMainColor Основной цвет, используемый в тёмных темах; формат RGB.
	DarkThemeMainColor int64 `json:"dark_theme_main_color"`
	// DarkThemeOtherColors Список из 1–3 дополнительных цветов, используемых в тёмных темах; формат RGB.
	DarkThemeOtherColors []int64 `json:"dark_theme_other_colors"`
}

// UniqueGift Этот объект описывает уникальный подарок, полученный путём улучшения обычного подарка.
type UniqueGift struct {
	// GiftID Идентификатор обычного подарка, из которого был улучшен подарок.
	GiftID string `json:"gift_id"`
	// BaseName Человекочитаемое название обычного подарка, из которого был улучшен этот уникальный подарок.
	BaseName string `json:"base_name"`
	// Name Уникальное имя подарка, используемое в ссылках и областях историй.
	Name string `json:"name"`
	// Number Уникальный номер улучшенного подарка среди подарков, улучшенных из того же обычного подарка.
	Number int64 `json:"number"`
	// Model Модель подарка.
	Model UniqueGiftModel `json:"model"`
	// Symbol Символ подарка.
	Symbol UniqueGiftSymbol `json:"symbol"`
	// Backdrop Фон подарка.
	Backdrop UniqueGiftBackdrop `json:"backdrop"`
	// IsPremium Истина, если исходный обычный подарок можно было купить исключительно подписчикам Telegram Premium.
	IsPremium bool `json:"is_premium,omitempty"`
	// IsBurned Истина, если подарок был использован для создания другого подарка и больше недоступен.
	IsBurned bool `json:"is_burned,omitempty"`
	// IsFromBlockchain Истина, если подарок назначен из блокчейна TON и не может быть перепродан или передан в Telegram.
	IsFromBlockchain bool `json:"is_from_blockchain,omitempty"`
	// Colors Цветовая схема владельца подарка для имени чата, ответов и предпросмотра ссылок.
	Colors UniqueGiftColors `json:"colors,omitempty"`
	// PublisherChat Информация о чате, опубликовавшем подарок.
	PublisherChat Chat `json:"publisher_chat,omitempty"`
}

// GiftInfo Описывает служебное сообщение об обычном подарке, который был отправлен или получен.
type GiftInfo struct {
	// Gift Информация о подарке.
	Gift Gift `json:"gift"`
	// OwnedGiftID Уникальный идентификатор полученного подарка для бота; присутствует только для подарков, полученных от имени бизнес-аккаунтов.
	OwnedGiftID string `json:"owned_gift_id,omitempty"`
	// ConvertStarCount Количество Telegram Stars, которое получатель может получить, конвертировав подарок; опущено, если конвертация в Telegram Stars невозможна.
	ConvertStarCount int64 `json:"convert_star_count,omitempty"`
	// PrepaidUpgradeStarCount Количество Telegram Stars, предварительно уплаченных за возможность улучшить подарок.
	PrepaidUpgradeStarCount int64 `json:"prepaid_upgrade_star_count,omitempty"`
	// IsUpgradeSeparate Истина, если улучшение подарка было куплено после отправки подарка.
	IsUpgradeSeparate bool `json:"is_upgrade_separate,omitempty"`
	// CanBeUpgraded Истина, если подарок может быть улучшен до уникального подарка.
	CanBeUpgraded bool `json:"can_be_upgraded,omitempty"`
	// Text Текст сообщения, добавленного к подарку.
	Text string `json:"text,omitempty"`
	// Entities Специальные сущности, которые встречаются в тексте.
	Entities []MessageEntity `json:"entities,omitempty"`
	// IsPrivate Истина, если отправитель и текст подарка показываются только получателю подарка; в противном случае их смогут видеть все.
	IsPrivate bool `json:"is_private,omitempty"`
	// UniqueGiftNumber Уникальный номер, зарезервированный за этим подарком при улучшении. См. поле number в UniqueGift.
	UniqueGiftNumber int64 `json:"unique_gift_number,omitempty"`
}

// UniqueGiftInfo Описывает служебное сообщение об уникальном подарке, который был отправлен или получен.
type UniqueGiftInfo struct {
	// Gift Информация о подарке.
	Gift UniqueGift `json:"gift"`
	// Origin Происхождение подарка: upgrade, transfer, resale, gifted_upgrade или offer.
	Origin string `json:"origin"`
	// Text Текст сообщения, добавленного к подарку.
	Text string `json:"text,omitempty"`
	// Entities Специальные сущности, которые встречаются в тексте.
	Entities []MessageEntity `json:"entities,omitempty"`
	// IsPrivate Истина, если отправитель и текст подарка показываются только получателю подарка; в противном случае их смогут видеть все.
	IsPrivate bool `json:"is_private,omitempty"`
	// LastResaleCurrency Валюта оплаты подарка, купленного у других пользователей: XTR или TON.
	LastResaleCurrency string `json:"last_resale_currency,omitempty"`
	// LastResaleAmount Для подарков, купленных у других пользователей, — цена, уплаченная за подарок, в Telegram Stars или нанограммах.
	LastResaleAmount int64 `json:"last_resale_amount,omitempty"`
	// OwnedGiftID Уникальный идентификатор полученного подарка для бота; присутствует только для подарков, полученных от имени бизнес-аккаунтов.
	OwnedGiftID string `json:"owned_gift_id,omitempty"`
	// TransferStarCount Количество Telegram Stars, которое нужно заплатить за передачу подарка; опущено, если бот не может передать подарок.
	TransferStarCount int64 `json:"transfer_star_count,omitempty"`
	// NextTransferDate Момент времени (Unix timestamp), когда подарок можно передать. Если этот момент в прошлом, подарок можно передать сейчас.
	NextTransferDate int64 `json:"next_transfer_date,omitempty"`
}

// OwnedGiftRegular Описывает обычный подарок, принадлежащий пользователю или чату.
type OwnedGiftRegular struct {
	// Type Тип подарка, всегда “regular”.
	Type string `json:"type"`
	// Gift Информация об обычном подарке.
	Gift Gift `json:"gift"`
	// OwnedGiftID Уникальный идентификатор подарка для бота; только для подарков, полученных от имени бизнес-аккаунтов.
	OwnedGiftID string `json:"owned_gift_id,omitempty"`
	// SenderUser Отправитель подарка, если это известный пользователь.
	SenderUser User `json:"sender_user,omitempty"`
	// SendDate Дата отправки подарка в формате Unix-времени.
	SendDate int64 `json:"send_date"`
	// Text Текст сообщения, добавленного к подарку.
	Text string `json:"text,omitempty"`
	// Entities Специальные сущности, которые встречаются в тексте.
	Entities []MessageEntity `json:"entities,omitempty"`
	// IsPrivate Истина, если отправитель и текст подарка показываются только получателю подарка; в противном случае их смогут видеть все.
	IsPrivate bool `json:"is_private,omitempty"`
	// IsSaved Истина, если подарок отображается на странице профиля аккаунта; только для подарков, полученных от имени бизнес-аккаунтов.
	IsSaved bool `json:"is_saved,omitempty"`
	// CanBeUpgraded Истина, если подарок может быть улучшен до уникального подарка; только для подарков, полученных от имени бизнес-аккаунтов.
	CanBeUpgraded bool `json:"can_be_upgraded,omitempty"`
	// WasRefunded Истина, если подарок был возвращён и больше недоступен.
	WasRefunded bool `json:"was_refunded,omitempty"`
	// ConvertStarCount Количество Telegram Stars, которое получатель может получить вместо подарка.
	ConvertStarCount int64 `json:"convert_star_count,omitempty"`
	// PrepaidUpgradeStarCount Количество Telegram Stars, уплаченных за возможность улучшить подарок.
	PrepaidUpgradeStarCount int64 `json:"prepaid_upgrade_star_count,omitempty"`
	// IsUpgradeSeparate Истина, если улучшение подарка было куплено после отправки подарка; только для подарков, полученных от имени бизнес-аккаунтов.
	IsUpgradeSeparate bool `json:"is_upgrade_separate,omitempty"`
	// UniqueGiftNumber Уникальный номер, зарезервированный за этим подарком при улучшении. См. поле number в UniqueGift.
	UniqueGiftNumber int64 `json:"unique_gift_number,omitempty"`
}

// OwnedGiftUnique Описывает уникальный подарок, полученный пользователем или чатом и находящийся у него.
type OwnedGiftUnique struct {
	// Type Тип подарка, всегда “unique”.
	Type string `json:"type"`
	// Gift Информация об уникальном подарке.
	Gift UniqueGift `json:"gift"`
	// OwnedGiftID Уникальный идентификатор полученного подарка для бота; только для подарков, полученных от имени бизнес-аккаунтов.
	OwnedGiftID string `json:"owned_gift_id,omitempty"`
	// SenderUser Отправитель подарка, если это известный пользователь.
	SenderUser User `json:"sender_user,omitempty"`
	// SendDate Дата отправки подарка в формате Unix-времени.
	SendDate int64 `json:"send_date"`
	// IsSaved Истина, если подарок отображается на странице профиля аккаунта; только для подарков, полученных от имени бизнес-аккаунтов.
	IsSaved bool `json:"is_saved,omitempty"`
	// CanBeTransferred Истина, если подарок может быть передан другому владельцу; только для подарков, полученных от имени бизнес-аккаунтов.
	CanBeTransferred bool `json:"can_be_transferred,omitempty"`
	// TransferStarCount Количество Telegram Stars, которое нужно заплатить за передачу подарка; опущено, если бот не может передать подарок.
	TransferStarCount int64 `json:"transfer_star_count,omitempty"`
	// NextTransferDate Момент времени (Unix timestamp), когда подарок можно передать. Если этот момент в прошлом, подарок можно передать сейчас.
	NextTransferDate int64 `json:"next_transfer_date,omitempty"`
}

// OwnedGifts Содержит список подарков, полученных пользователем или чатом и находящихся у него.
type OwnedGifts struct {
	// TotalCount Общее число подарков, принадлежащих пользователю или чату.
	TotalCount int64 `json:"total_count"`
	// Gifts Список подарков.
	Gifts []OwnedGift `json:"gifts"`
	// NextOffset Смещение для следующего запроса. Если пусто, других результатов нет.
	NextOffset string `json:"next_offset,omitempty"`
}

// UnmarshalJSON Десериализация объекта OwnedGifts с union-полями.
func (og *OwnedGifts) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "OwnedGifts: не удалось разобрать union-поле %s: %v."
	type ownedGiftsAlias OwnedGifts
	var (
		aux = struct {
			Gifts []json.RawMessage `json:"gifts"`
			*ownedGiftsAlias
		}{ownedGiftsAlias: (*ownedGiftsAlias)(og)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Gifts) > 0 {
		og.Gifts = make([]OwnedGift, 0, len(aux.Gifts))
		for _, raw := range aux.Gifts {
			var item OwnedGift
			if item, err = unmarshalOwnedGift(raw); err != nil {
				err = fmt.Errorf(errTemplate, "gifts", err)
				return
			}
			og.Gifts = append(og.Gifts, item)
		}
	}

	return
}

// AcceptedGiftTypes Этот объект описывает типы подарков, которые можно подарить пользователю или чату.
type AcceptedGiftTypes struct {
	// UnlimitedGifts Истина, если разрешены обычные подарки без ограничений.
	UnlimitedGifts bool `json:"unlimited_gifts"`
	// LimitedGifts Истина, если принимаются ограниченные обычные подарки.
	LimitedGifts bool `json:"limited_gifts"`
	// UniqueGifts Истина, если разрешены уникальные подарки или подарки, которые можно бесплатно улучшить до уникальных.
	UniqueGifts bool `json:"unique_gifts"`
	// PremiumSubscription Истина, если принята подписка Telegram Premium.
	PremiumSubscription bool `json:"premium_subscription"`
	// GiftsFromChannels Истина, если разрешена передача уникальных подарков из каналов.
	GiftsFromChannels bool `json:"gifts_from_channels"`
}

// InputPaidMediaPhoto Отправляемое платное медиа — фото.
type InputPaidMediaPhoto struct {
	// Type Тип медиа, должно быть photo.
	Type string `json:"type"`
	// Media Файл для отправки: file_id, HTTP URL или attach://<file_attach_name>.
	Media string `json:"media"`
}

// InputPaidMediaVideo Отправляемое платное медиа — видео.
type InputPaidMediaVideo struct {
	// Type Тип медиа, должно быть video.
	Type string `json:"type"`
	// Media Файл для отправки: file_id, HTTP URL или attach://<file_attach_name>.
	Media string `json:"media"`
	// Thumbnail Миниатюра отправленного файла в формате JPEG размером менее 200 КБ.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Cover Обложка видео в сообщении: file_id, HTTP URL или attach://<file_attach_name>.
	Cover string `json:"cover,omitempty"`
	// StartTimestamp Начальная метка времени видео в сообщении.
	StartTimestamp int64 `json:"start_timestamp,omitempty"`
	// Width Ширина видео.
	Width int32 `json:"width,omitempty"`
	// Height Высота видео.
	Height int32 `json:"height,omitempty"`
	// Duration Длительность видео в секундах.
	Duration int32 `json:"duration,omitempty"`
	// SupportsStreaming Истина, если загруженное видео подходит для потоковой передачи.
	SupportsStreaming bool `json:"supports_streaming,omitempty"`
}

// InputPaidMediaLivePhoto Отправляемое платное медиа — живое фото.
type InputPaidMediaLivePhoto struct {
	// Type Тип медиа, должно быть live_photo.
	Type string `json:"type"`
	// Media Видео живого фото для отправки: file_id или attach://<file_attach_name>.
	Media string `json:"media"`
	// Photo Статичное фото для отправки: file_id или attach://<file_attach_name>.
	Photo string `json:"photo"`
}
