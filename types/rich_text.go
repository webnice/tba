package types

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// RichTextArray Список элементов форматированного текста. Массив RichText —
// самостоятельный вариант значения union-типа RichText по спецификации
// Bot API, наряду со строкой обычного текста и типизированными объектами.
type RichTextArray []RichText

// richTextUnion Маркер варианта union-типа RichText.
//
//goland:noinspection GoMixedReceiverTypes
func (RichTextArray) richTextUnion() {}

// UnmarshalJSON Десериализация списка элементов форматированного текста.
//
//goland:noinspection GoMixedReceiverTypes
func (rta *RichTextArray) UnmarshalJSON(data []byte) (err error) {
	var (
		raw  []json.RawMessage
		item RichText
		n    int
	)

	if err = json.Unmarshal(data, &raw); err != nil {
		return
	}
	*rta = make(RichTextArray, 0, len(raw))
	for n = range raw {
		if item, err = unmarshalRichText(raw[n]); err != nil {
			return
		}
		*rta = append(*rta, item)
	}

	return
}

// RichTextText Обычный текст. По спецификации Bot API обычный текст в RichText
// представлен JSON-строкой без обёртки {"type":"text",...}; поле Type заполняется
// значением "text" при десериализации для единообразия с остальными вариантами.
type RichTextText struct {
	// Type Тип обогащённого текста, всегда “text”.
	Type string `json:"type"`
	// Text Текст.
	Text string `json:"text"`
}

// MarshalJSON Сериализация обычного текста в виде JSON-строки.
//
//goland:noinspection GoMixedReceiverTypes
func (rtt RichTextText) MarshalJSON() ([]byte, error) {
	return json.Marshal(rtt.Text)
}

// UnmarshalJSON Десериализация обычного текста из JSON-строки или объекта с полем text.
//
//goland:noinspection GoMixedReceiverTypes
func (rtt *RichTextText) UnmarshalJSON(data []byte) (err error) {
	const errEmpty = "RichTextText: пустое значение."
	var (
		trimmed = bytes.TrimSpace(data)
		aux     struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
	)

	if len(trimmed) == 0 {
		return fmt.Errorf(errEmpty)
	}
	if trimmed[0] == '"' {
		if err = json.Unmarshal(trimmed, &rtt.Text); err != nil {
			return
		}
		rtt.Type = "text"
		return
	}
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	rtt.Type = aux.Type
	rtt.Text = aux.Text
	if rtt.Type == "" {
		rtt.Type = "text"
	}

	return
}

// RichTextBold Жирный текст.
type RichTextBold struct {
	// Type Тип обогащённого текста, всегда “bold”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichTextBold с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtb *RichTextBold) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextBold: не удалось разобрать union-поле %s: %v."
	type richTextBoldAlias RichTextBold
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextBoldAlias
		}{richTextBoldAlias: (*richTextBoldAlias)(rtb)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtb.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextItalic Курсивный текст.
type RichTextItalic struct {
	// Type Тип обогащённого текста, всегда “italic”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichTextItalic с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rti *RichTextItalic) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextItalic: не удалось разобрать union-поле %s: %v."
	type richTextItalicAlias RichTextItalic
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextItalicAlias
		}{richTextItalicAlias: (*richTextItalicAlias)(rti)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rti.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextUnderline Подчёркнутый текст.
type RichTextUnderline struct {
	// Type Тип обогащённого текста, всегда “underline”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichTextUnderline с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtun *RichTextUnderline) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextUnderline: не удалось разобрать union-поле %s: %v."
	type richTextUnderlineAlias RichTextUnderline
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextUnderlineAlias
		}{richTextUnderlineAlias: (*richTextUnderlineAlias)(rtun)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtun.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextStrikethrough Зачёркнутый текст.
type RichTextStrikethrough struct {
	// Type Тип обогащённого текста, всегда “strikethrough”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichTextStrikethrough с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtst *RichTextStrikethrough) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextStrikethrough: не удалось разобрать union-поле %s: %v."
	type richTextStrikethroughAlias RichTextStrikethrough
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextStrikethroughAlias
		}{richTextStrikethroughAlias: (*richTextStrikethroughAlias)(rtst)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtst.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextSpoiler Текст, скрытый спойлером.
type RichTextSpoiler struct {
	// Type Тип обогащённого текста, всегда “spoiler”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichTextSpoiler с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtsp *RichTextSpoiler) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextSpoiler: не удалось разобрать union-поле %s: %v."
	type richTextSpoilerAlias RichTextSpoiler
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextSpoilerAlias
		}{richTextSpoilerAlias: (*richTextSpoilerAlias)(rtsp)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtsp.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextDateTime Отформатированные дата и время.
type RichTextDateTime struct {
	// Type Тип обогащённого текста, всегда “date_time”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// UnixTime Время Unix, связанное с сущностью.
	UnixTime int64 `json:"unix_time"`
	// DateTimeFormat Строка, определяющая форматирование даты и времени. Подробнее см. форматирование сущностей даты и времени.
	DateTimeFormat string `json:"date_time_format"`
}

// UnmarshalJSON Десериализация объекта RichTextDateTime с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtdt *RichTextDateTime) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextDateTime: не удалось разобрать union-поле %s: %v."
	type richTextDateTimeAlias RichTextDateTime
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextDateTimeAlias
		}{richTextDateTimeAlias: (*richTextDateTimeAlias)(rtdt)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtdt.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextTextMention Упоминание пользователя Telegram по его идентификатору.
type RichTextTextMention struct {
	// Type Тип обогащённого текста, всегда “text_mention”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// User Упомянутый пользователь.
	User User `json:"user"`
}

// UnmarshalJSON Десериализация объекта RichTextTextMention с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rttm *RichTextTextMention) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextTextMention: не удалось разобрать union-поле %s: %v."
	type richTextTextMentionAlias RichTextTextMention
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextTextMentionAlias
		}{richTextTextMentionAlias: (*richTextTextMentionAlias)(rttm)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rttm.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextSubscript Подстрочный текст.
type RichTextSubscript struct {
	// Type Тип обогащённого текста, всегда “subscript”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichTextSubscript с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtsub *RichTextSubscript) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextSubscript: не удалось разобрать union-поле %s: %v."
	type richTextSubscriptAlias RichTextSubscript
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextSubscriptAlias
		}{richTextSubscriptAlias: (*richTextSubscriptAlias)(rtsub)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtsub.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextSuperscript Надстрочный текст.
type RichTextSuperscript struct {
	// Type Тип обогащённого текста, всегда “superscript”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichTextSuperscript с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtsup *RichTextSuperscript) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextSuperscript: не удалось разобрать union-поле %s: %v."
	type richTextSuperscriptAlias RichTextSuperscript
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextSuperscriptAlias
		}{richTextSuperscriptAlias: (*richTextSuperscriptAlias)(rtsup)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtsup.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextMarked Выделенный текст.
type RichTextMarked struct {
	// Type Тип обогащённого текста, всегда “marked”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichTextMarked с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtmk *RichTextMarked) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextMarked: не удалось разобрать union-поле %s: %v."
	type richTextMarkedAlias RichTextMarked
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextMarkedAlias
		}{richTextMarkedAlias: (*richTextMarkedAlias)(rtmk)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtmk.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextCode Текст моноширинным шрифтом.
type RichTextCode struct {
	// Type Тип обогащённого текста, всегда “code”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichTextCode с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtco *RichTextCode) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextCode: не удалось разобрать union-поле %s: %v."
	type richTextCodeAlias RichTextCode
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextCodeAlias
		}{richTextCodeAlias: (*richTextCodeAlias)(rtco)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtco.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextCustomEmoji Пользовательское эмодзи.
type RichTextCustomEmoji struct {
	// Type Тип обогащённого текста, всегда “custom_emoji”.
	Type string `json:"type"`
	// CustomEmojiID Уникальный идентификатор пользовательского эмодзи. Используйте getCustomEmojiStickers, чтобы получить полную информацию о стикере.
	CustomEmojiID string `json:"custom_emoji_id"`
	// AlternativeText Альтернативное эмодзи для пользовательского эмодзи.
	AlternativeText string `json:"alternative_text"`
}

// RichTextMathematicalExpression Математическое выражение.
type RichTextMathematicalExpression struct {
	// Type Тип обогащённого текста, всегда “mathematical_expression”.
	Type string `json:"type"`
	// Expression Выражение в формате LaTeX.
	Expression string `json:"expression"`
}

// RichTextURL Текст со ссылкой.
type RichTextURL struct {
	// Type Тип обогащённого текста, всегда “url”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// URL URL ссылки.
	URL string `json:"url"`
}

// UnmarshalJSON Десериализация объекта RichTextURL с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtu *RichTextURL) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextURL: не удалось разобрать union-поле %s: %v."
	type richTextURLAlias RichTextURL
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextURLAlias
		}{richTextURLAlias: (*richTextURLAlias)(rtu)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtu.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextEmailAddress Текст с адресом электронной почты.
type RichTextEmailAddress struct {
	// Type Тип обогащённого текста, всегда “email_address”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// EmailAddress Адрес электронной почты.
	EmailAddress string `json:"email_address"`
}

// UnmarshalJSON Десериализация объекта RichTextEmailAddress с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtea *RichTextEmailAddress) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextEmailAddress: не удалось разобрать union-поле %s: %v."
	type richTextEmailAddressAlias RichTextEmailAddress
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextEmailAddressAlias
		}{richTextEmailAddressAlias: (*richTextEmailAddressAlias)(rtea)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtea.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextPhoneNumber Текст с номером телефона.
type RichTextPhoneNumber struct {
	// Type Тип обогащённого текста, всегда “phone_number”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// PhoneNumber Номер телефона.
	PhoneNumber string `json:"phone_number"`
}

// UnmarshalJSON Десериализация объекта RichTextPhoneNumber с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtpn *RichTextPhoneNumber) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextPhoneNumber: не удалось разобрать union-поле %s: %v."
	type richTextPhoneNumberAlias RichTextPhoneNumber
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextPhoneNumberAlias
		}{richTextPhoneNumberAlias: (*richTextPhoneNumberAlias)(rtpn)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtpn.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextBankCardNumber Текст с номером банковской карты.
type RichTextBankCardNumber struct {
	// Type Тип обогащённого текста, всегда “bank_card_number”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// BankCardNumber Номер банковской карты.
	BankCardNumber string `json:"bank_card_number"`
}

// UnmarshalJSON Десериализация объекта RichTextBankCardNumber с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtbcn *RichTextBankCardNumber) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextBankCardNumber: не удалось разобрать union-поле %s: %v."
	type richTextBankCardNumberAlias RichTextBankCardNumber
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextBankCardNumberAlias
		}{richTextBankCardNumberAlias: (*richTextBankCardNumberAlias)(rtbcn)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtbcn.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextTonAddress Адрес в блокчейне TON.
type RichTextTonAddress struct {
	// Type Тип обогащённого текста, всегда “ton_address”.
	Type string `json:"type"`
	// Text Текст адреса.
	Text RichText `json:"text"`
	// Address Адрес.
	Address string `json:"address"`
}

// UnmarshalJSON Десериализация объекта RichTextTonAddress с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtta *RichTextTonAddress) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextTonAddress: не удалось разобрать union-поле %s: %v."
	type richTextTonAddressAlias RichTextTonAddress
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextTonAddressAlias
		}{richTextTonAddressAlias: (*richTextTonAddressAlias)(rtta)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtta.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextMention Упоминание по имени пользователя.
type RichTextMention struct {
	// Type Тип обогащённого текста, всегда “mention”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// Username Имя пользователя.
	Username string `json:"username"`
}

// UnmarshalJSON Десериализация объекта RichTextMention с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtm *RichTextMention) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextMention: не удалось разобрать union-поле %s: %v."
	type richTextMentionAlias RichTextMention
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextMentionAlias
		}{richTextMentionAlias: (*richTextMentionAlias)(rtm)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtm.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextHashtag Хэштег.
type RichTextHashtag struct {
	// Type Тип обогащённого текста, всегда “hashtag”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// Hashtag Хештег.
	Hashtag string `json:"hashtag"`
}

// UnmarshalJSON Десериализация объекта RichTextHashtag с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rth *RichTextHashtag) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextHashtag: не удалось разобрать union-поле %s: %v."
	type richTextHashtagAlias RichTextHashtag
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextHashtagAlias
		}{richTextHashtagAlias: (*richTextHashtagAlias)(rth)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rth.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextCashtag Кэштег.
type RichTextCashtag struct {
	// Type Тип обогащённого текста, всегда “cashtag”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// Cashtag Кэштег.
	Cashtag string `json:"cashtag"`
}

// UnmarshalJSON Десериализация объекта RichTextCashtag с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtca *RichTextCashtag) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextCashtag: не удалось разобрать union-поле %s: %v."
	type richTextCashtagAlias RichTextCashtag
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextCashtagAlias
		}{richTextCashtagAlias: (*richTextCashtagAlias)(rtca)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtca.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextBotCommand Команда бота.
type RichTextBotCommand struct {
	// Type Тип обогащённого текста, всегда “bot_command”.
	Type string `json:"type"`
	// Text Текст.
	Text RichText `json:"text"`
	// BotCommand Команда бота.
	BotCommand string `json:"bot_command"`
}

// UnmarshalJSON Десериализация объекта RichTextBotCommand с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtbc *RichTextBotCommand) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextBotCommand: не удалось разобрать union-поле %s: %v."
	type richTextBotCommandAlias RichTextBotCommand
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextBotCommandAlias
		}{richTextBotCommandAlias: (*richTextBotCommandAlias)(rtbc)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtbc.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextButton Кнопка.
type RichTextButton struct {
	// Type Тип обогащённого текста, всегда “button”.
	Type string `json:"type"`
	// Button Кнопка.
	Button RichMessageButton `json:"button"`
}

// RichTextAnchor Якорь.
type RichTextAnchor struct {
	// Type Тип обогащённого текста, всегда “anchor”.
	Type string `json:"type"`
	// Name Имя якоря.
	Name string `json:"name"`
}

// RichTextAnchorLink Ссылка на якорь.
type RichTextAnchorLink struct {
	// Type Тип обогащённого текста, всегда “anchor_link”.
	Type string `json:"type"`
	// Text Текст ссылки.
	Text RichText `json:"text"`
	// AnchorName Имя якоря. Если имя пустое, ссылка возвращает пользователя в начало сообщения.
	AnchorName string `json:"anchor_name"`
}

// UnmarshalJSON Десериализация объекта RichTextAnchorLink с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtal *RichTextAnchorLink) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextAnchorLink: не удалось разобрать union-поле %s: %v."
	type richTextAnchorLinkAlias RichTextAnchorLink
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextAnchorLinkAlias
		}{richTextAnchorLinkAlias: (*richTextAnchorLinkAlias)(rtal)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtal.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextReference Ссылка.
type RichTextReference struct {
	// Type Тип обогащённого текста, всегда “reference”.
	Type string `json:"type"`
	// Text Текст ссылки.
	Text RichText `json:"text"`
	// Name Имя ссылки.
	Name string `json:"name"`
}

// UnmarshalJSON Десериализация объекта RichTextReference с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtr *RichTextReference) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextReference: не удалось разобрать union-поле %s: %v."
	type richTextReferenceAlias RichTextReference
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextReferenceAlias
		}{richTextReferenceAlias: (*richTextReferenceAlias)(rtr)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtr.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichTextReferenceLink Ссылка на источник.
type RichTextReferenceLink struct {
	// Type Тип обогащённого текста, всегда “reference_link”.
	Type string `json:"type"`
	// Text Текст ссылки.
	Text RichText `json:"text"`
	// ReferenceName Имя ссылки.
	ReferenceName string `json:"reference_name"`
}

// UnmarshalJSON Десериализация объекта RichTextReferenceLink с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rtrl *RichTextReferenceLink) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichTextReferenceLink: не удалось разобрать union-поле %s: %v."
	type richTextReferenceLinkAlias RichTextReferenceLink
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richTextReferenceLinkAlias
		}{richTextReferenceLinkAlias: (*richTextReferenceLinkAlias)(rtrl)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rtrl.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}
