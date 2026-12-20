package types

import (
	"encoding/json"
	"fmt"
)

// RichMessage Расширенное отформатированное сообщение.
type RichMessage struct {
	// Blocks Содержание сообщения.
	Blocks []RichBlock `json:"blocks"`
	// IsRTL Истина, если расширенное сообщение должно отображаться справа налево.
	IsRTL bool `json:"is_rtl,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichMessage с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (rm *RichMessage) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichMessage: не удалось разобрать union-поле %s: %v."
	type richMessageAlias RichMessage
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			*richMessageAlias
		}{richMessageAlias: (*richMessageAlias)(rm)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		rm.Blocks = make([]RichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item RichBlock
			if item, err = unmarshalRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			rm.Blocks = append(rm.Blocks, item)
		}
	}

	return
}

// InputRichMessage Описывает rich-сообщение для отправки. Должно использоваться ровно одно из полей html, markdown или blocks.
type InputRichMessage struct {
	// Blocks Содержание rich-сообщения для отправки, описанное в виде списка блоков.
	Blocks []InputRichBlock `json:"blocks,omitempty"`
	// HTML Содержание rich-сообщения для отправки, описанное с использованием форматирования HTML.
	HTML string `json:"html,omitempty"`
	// Markdown Содержание rich-сообщения для отправки, описанное с использованием форматирования Markdown.
	Markdown string `json:"markdown,omitempty"`
	// Media Список медиа, указанных в полях markdown или html с помощью ссылок tg://photo?id=, tg://video?id=, tg://document?id= и tg://audio?id=.
	Media []InputRichMessageMedia `json:"media,omitempty"`
	// IsRTL Истина, если расширенное сообщение должно показываться справа налево.
	IsRTL bool `json:"is_rtl,omitempty"`
	// SkipEntityDetection Истина, чтобы пропустить автоматическое определение сущностей в тексте (URL, упоминаний, хэштегов, команд бота и т. п.).
	SkipEntityDetection bool `json:"skip_entity_detection,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichMessage с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (irm *InputRichMessage) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichMessage: не удалось разобрать union-поле %s: %v."
	type inputRichMessageAlias InputRichMessage
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			*inputRichMessageAlias
		}{inputRichMessageAlias: (*inputRichMessageAlias)(irm)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		irm.Blocks = make([]InputRichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item InputRichBlock
			if item, err = unmarshalInputRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			irm.Blocks = append(irm.Blocks, item)
		}
	}

	return
}

// InputRichMessageMedia Описывает медиаэлемент, встроенный в исходящее rich-сообщение.
type InputRichMessageMedia struct {
	// ID Уникальный идентификатор медиа, использованного в ссылке tg://photo?id=, tg://video?id=, tg://document?id= или tg://audio?id=.
	ID string `json:"id"`
	// Media Медиафайл для отправки. Всё, кроме самого медиафайла и его свойств, игнорируется.
	Media InputMedia `json:"media"`
}

// UnmarshalJSON Десериализация объекта InputRichMessageMedia с union-полями.
//
//goland:noinspection GoErrorStringFormat
func (irmm *InputRichMessageMedia) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichMessageMedia: не удалось разобрать union-поле %s: %v."
	type inputRichMessageMediaAlias InputRichMessageMedia
	var (
		aux = struct {
			Media json.RawMessage `json:"media"`
			*inputRichMessageMediaAlias
		}{inputRichMessageMediaAlias: (*inputRichMessageMediaAlias)(irmm)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Media) > 0 {
		if irmm.Media, err = unmarshalInputMedia(aux.Media); err != nil {
			err = fmt.Errorf(errTemplate, "media", err)
			return
		}
	}

	return
}

// RichMessageButton Этот объект представляет кнопку в RichMessage. Для указания типа кнопки должно использоваться ровно одно поле, кроме text и style.
type RichMessageButton struct {
	// Text Текст кнопки. Может содержать только обычный текст и сущности RichTextCustomEmoji и RichTextDateTime.
	Text RichText `json:"text"`
	// Style Стиль кнопки. Должен быть одним из “danger”, “success”, “primary” или “link” (кнопка отображается как обычная ссылка без границ).
	Style string `json:"style,omitempty"`
	// URL HTTP или tg:// URL, который откроется при нажатии на кнопку.
	URL string `json:"url,omitempty"`
	// CallbackData Данные для отправки боту в запросе обратного вызова при нажатии кнопки, 1–64 байта.
	CallbackData string `json:"callback_data,omitempty"`
	// WebApp Описание Web App, которое будет запущено при нажатии пользователем кнопки.
	WebApp *WebAppInfo `json:"web_app,omitempty"`
	// LoginURL HTTPS URL для автоматической авторизации пользователя. Можно использовать вместо Telegram Login Widget.
	LoginURL *LoginURL `json:"login_url,omitempty"`
	// SwitchInlineQuery Если задано, нажатие кнопки предложит выбрать чат и вставить имя пользователя бота и указанный запрос в поле ввода.
	SwitchInlineQuery string `json:"switch_inline_query,omitempty"`
	// SwitchInlineQueryCurrentChat Если задано, нажатие кнопки вставит имя пользователя бота и указанный встроенный запрос в поле ввода текущего чата.
	SwitchInlineQueryCurrentChat string `json:"switch_inline_query_current_chat,omitempty"`
	// SwitchInlineQueryChosenChat Если задано, нажатие кнопки предложит выбрать чат указанного типа и вставить имя пользователя бота и указанный запрос в поле ввода.
	SwitchInlineQueryChosenChat *SwitchInlineQueryChosenChat `json:"switch_inline_query_chosen_chat,omitempty"`
	// CopyText Кнопка, копирующая указанный текст в буфер обмена.
	CopyText *CopyTextButton `json:"copy_text,omitempty"`
	// Disabled Если задано, кнопка отключена и ничего не делает.
	Disabled *DisabledButton `json:"disabled,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichMessageButton с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (rmb *RichMessageButton) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichMessageButton: не удалось разобрать union-поле %s: %v."
	type richMessageButtonAlias RichMessageButton
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richMessageButtonAlias
		}{richMessageButtonAlias: (*richMessageButtonAlias)(rmb)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rmb.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// Widget Этот объект описывает виджет HTML.
type Widget struct {
	// ID Уникальный идентификатор общего виджета, который можно использовать для повторной отправки виджета методом sendSharedWidget.
	ID string `json:"id,omitempty"`
	// Width Ширина виджета в логических пикселях; не указывается, если виджет должен занимать всю ширину пузыря сообщения.
	Width int32 `json:"width,omitempty"`
	// Height Высота виджета в логических пикселях; не указывается, если высота виджета не фиксирована.
	Height int32 `json:"height,omitempty"`
	// HTML HTML-код виджета.
	HTML string `json:"html"`
	// PublicData Публичные данные виджета, которые доступны везде, где показывается виджет.
	PublicData string `json:"public_data,omitempty"`
	// ChatData Данные виджета, относящиеся к сообщению.
	ChatData string `json:"chat_data,omitempty"`
}

// WidgetQueryTypeData Запрос содержит данные для бота.
type WidgetQueryTypeData struct {
	// Type Тип запроса, всегда “data”.
	Type string `json:"type"`
	// WalletCard Карта кошелька TON пользователя, отправившего запрос, если она была отправлена боту вместе с запросом.
	WalletCard *TonWalletCard `json:"wallet_card,omitempty"`
}

// WidgetQueryTypeSignData Запрос содержит данные, подписанные кошельком TON пользователя, отправившего запрос.
type WidgetQueryTypeSignData struct {
	// Type Тип запроса, всегда “sign_data”.
	Type string `json:"type"`
	// Wallet Кошелёк, подписавший данные.
	Wallet WidgetQueryWallet `json:"wallet"`
	// SignData Подписанные данные, сериализованные в JSON.
	SignData string `json:"sign_data"`
}

// WidgetQueryTypeSentTransaction Запрос уведомляет бота о транзакции, отправленной с кошелька TON пользователя, отправившего запрос.
type WidgetQueryTypeSentTransaction struct {
	// Type Тип запроса, всегда “sent_transaction”.
	Type string `json:"type"`
	// Wallet Кошелёк, с которого была отправлена транзакция.
	Wallet WidgetQueryWallet `json:"wallet"`
	// MsgHash Значение msg_hash транзакции.
	MsgHash string `json:"msg_hash"`
}

// WidgetQueryWallet Этот объект описывает кошелёк TON пользователя, используемый в запросе от виджета.
type WidgetQueryWallet struct {
	// Address Адрес кошелька.
	Address string `json:"address"`
	// Amount Баланс кошелька в наименьших единицах криптовалюты в виде десятичного числа.
	Amount string `json:"amount"`
	// PublicKey Публичный ключ кошелька в шестнадцанадцатеричной кодировке; не указывается, если неизвестен.
	PublicKey string `json:"public_key,omitempty"`
	// StateInit Сериализованный StateInit контракта кошелька в кодировке Base64.
	StateInit string `json:"state_init,omitempty"`
}

// WidgetQuery Этот объект представляет входящий запрос от виджета в сообщении, отправленном ботом или через бота.
type WidgetQuery struct {
	// ID Уникальный идентификатор этого запроса.
	ID string `json:"id"`
	// From Отправитель.
	From User `json:"from"`
	// Chat Чат с сообщением, содержащим виджет; опускается, если виджет находится во встроенном сообщении.
	Chat *Chat `json:"chat,omitempty"`
	// MessageID Идентификатор сообщения, содержащего виджет; не указывается, если виджет находится во встроенном сообщении.
	MessageID int64 `json:"message_id,omitempty"`
	// InlineMessageID Идентификатор встроенного сообщения, содержащего виджет.
	InlineMessageID string `json:"inline_message_id,omitempty"`
	// ChatInstance Глобальный идентификатор, однозначно соответствующий чату, в который было отправлено сообщение с виджетом.
	ChatInstance string `json:"chat_instance"`
	// ChatType Для виджетов во встроенных сообщениях — тип чата, в который было отправлено сообщение.
	ChatType string `json:"chat_type,omitempty"`
	// Type Тип запроса.
	Type WidgetQueryType `json:"type"`
	// Data Данные запроса, 1–64 байта.
	Data string `json:"data"`
	// WidgetID Уникальный идентификатор общего виджета, отправившего запрос; опускается, если виджет не является общим.
	WidgetID string `json:"widget_id,omitempty"`
}

// UnmarshalJSON Десериализация объекта WidgetQuery с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (wq *WidgetQuery) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "WidgetQuery: не удалось разобрать union-поле %s: %v."
	type widgetQueryAlias WidgetQuery
	var (
		aux = struct {
			Type json.RawMessage `json:"type"`
			*widgetQueryAlias
		}{widgetQueryAlias: (*widgetQueryAlias)(wq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Type) > 0 {
		if wq.Type, err = unmarshalWidgetQueryType(aux.Type); err != nil {
			err = fmt.Errorf(errTemplate, "type", err)
			return
		}
	}

	return
}

// SharedWidgetQuery Этот объект представляет входящий запрос из пересланного сообщения с общим виджетом, созданным ботом.
type SharedWidgetQuery struct {
	// ID Уникальный идентификатор этого запроса.
	ID string `json:"id"`
	// From Отправитель.
	From User `json:"from"`
	// Type Тип запроса.
	Type WidgetQueryType `json:"type"`
	// Data Данные запроса, 1–64 байта.
	Data string `json:"data"`
	// WidgetID Уникальный идентификатор общего виджета, отправившего запрос.
	WidgetID string `json:"widget_id"`
}

// UnmarshalJSON Десериализация объекта SharedWidgetQuery с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (swq *SharedWidgetQuery) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "SharedWidgetQuery: не удалось разобрать union-поле %s: %v."
	type sharedWidgetQueryAlias SharedWidgetQuery
	var (
		aux = struct {
			Type json.RawMessage `json:"type"`
			*sharedWidgetQueryAlias
		}{sharedWidgetQueryAlias: (*sharedWidgetQueryAlias)(swq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Type) > 0 {
		if swq.Type, err = unmarshalWidgetQueryType(aux.Type); err != nil {
			err = fmt.Errorf(errTemplate, "type", err)
			return
		}
	}

	return
}

// TonWalletCard Этот объект описывает карточку кошелька TON, которая показывается всем на странице профиля пользователя.
type TonWalletCard struct {
	// Address Адрес кошелька.
	Address string `json:"address"`
	// Amount Баланс кошелька в наименьших единицах криптовалюты в виде десятичного числа.
	Amount string `json:"amount"`
	// Stickers Стикеры, размещённые на открытке.
	Stickers []TonWalletCardSticker `json:"stickers"`
	// BackgroundNFTAddress Адрес NFT одного из стикеров, цвета которого должны использоваться для фона карточки.
	BackgroundNFTAddress string `json:"background_nft_address,omitempty"`
}

// TonWalletCardSticker Этот объект описывает стикер на карточке кошелька TON.
type TonWalletCardSticker struct {
	// Position Позиция стикера на карточке.
	Position AreaPosition `json:"position"`
	// NFT NFT, показываемый как стикер.
	NFT TonNFT `json:"nft"`
}

// TonNFT Этот объект представляет NFT в блокчейне TON.
type TonNFT struct {
	// Address Адрес NFT.
	Address string `json:"address"`
	// CollectionAddress Адрес коллекции, к которой принадлежит NFT; опускается, если неизвестно.
	CollectionAddress string `json:"collection_address,omitempty"`
	// Index Индекс NFT среди всех NFT коллекции в виде десятичного числа.
	Index string `json:"index"`
	// Name Имя NFT.
	Name string `json:"name"`
	// Description Описание NFT.
	Description string `json:"description"`
	// Attributes Атрибуты NFT.
	Attributes []TonNFTAttribute `json:"attributes,omitempty"`
	// Gift Уникальный подарок, соответствующий NFT.
	Gift *UniqueGift `json:"gift,omitempty"`
}

// TonNFTAttribute Этот объект представляет атрибут NFT в блокчейне TON.
type TonNFTAttribute struct {
	// TraitType Тип признака атрибута.
	TraitType string `json:"trait_type"`
	// Value Значение атрибута.
	Value string `json:"value"`
}
