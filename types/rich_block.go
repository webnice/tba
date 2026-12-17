package types

import (
	"encoding/json"
	"fmt"
)

// RichBlockParagraph Текстовый абзац, соответствующий HTML-тегу `<p>`.
type RichBlockParagraph struct {
	// Type Тип блока, всегда “paragraph”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichBlockParagraph с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbp *RichBlockParagraph) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockParagraph: не удалось разобрать union-поле %s: %v."
	type richBlockParagraphAlias RichBlockParagraph
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richBlockParagraphAlias
		}{richBlockParagraphAlias: (*richBlockParagraphAlias)(rbp)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rbp.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichBlockSectionHeading Заголовок раздела, соответствующий HTML-тегам `<h1>`, `<h2>`, `<h3>`, `<h4>`, `<h5>` или `<h6>`.
type RichBlockSectionHeading struct {
	// Type Тип блока, всегда “heading”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
	// Size Относительный размер шрифта текста; 1-6, 1 — самый большой, 6 — самый маленький.
	Size int64 `json:"size"`
}

// UnmarshalJSON Десериализация объекта RichBlockSectionHeading с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbsh *RichBlockSectionHeading) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockSectionHeading: не удалось разобрать union-поле %s: %v."
	type richBlockSectionHeadingAlias RichBlockSectionHeading
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richBlockSectionHeadingAlias
		}{richBlockSectionHeadingAlias: (*richBlockSectionHeadingAlias)(rbsh)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rbsh.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichBlockPreformatted Предварительно отформатированный текстовый блок, соответствующий вложенным HTML-тегам `<pre>` и `<code>`.
type RichBlockPreformatted struct {
	// Type Тип блока, всегда “pre”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
	// Language Язык программирования текста.
	Language string `json:"language,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockPreformatted с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbpre *RichBlockPreformatted) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockPreformatted: не удалось разобрать union-поле %s: %v."
	type richBlockPreformattedAlias RichBlockPreformatted
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richBlockPreformattedAlias
		}{richBlockPreformattedAlias: (*richBlockPreformattedAlias)(rbpre)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rbpre.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichBlockFooter Колонтитул, соответствующий HTML-тегу `<footer>`.
type RichBlockFooter struct {
	// Type Тип блока, всегда “footer”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichBlockFooter с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbf *RichBlockFooter) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockFooter: не удалось разобрать union-поле %s: %v."
	type richBlockFooterAlias RichBlockFooter
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richBlockFooterAlias
		}{richBlockFooterAlias: (*richBlockFooterAlias)(rbf)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rbf.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichBlockDivider Разделитель, соответствующий HTML-тегу `<hr/>`.
type RichBlockDivider struct {
	// Type Тип блока, всегда “divider”.
	Type string `json:"type"`
}

// RichBlockMathematicalExpression Блок с математическим выражением в формате LaTeX, соответствующий пользовательскому HTML-тегу `<tg-math-block>`.
type RichBlockMathematicalExpression struct {
	// Type Тип блока, всегда “mathematical_expression”.
	Type string `json:"type"`
	// Expression Математическое выражение в формате LaTeX.
	Expression string `json:"expression"`
}

// RichBlockAnchor Блок с якорем, соответствующий HTML-тегу `<a>` с атрибутом `name`.
type RichBlockAnchor struct {
	// Type Тип блока, всегда “anchor”.
	Type string `json:"type"`
	// Name Имя якоря.
	Name string `json:"name"`
}

// RichBlockList Список блоков, соответствующий HTML-тегу `<ul>` или `<ol>` с несколькими вложенными тегами `<li>`.
type RichBlockList struct {
	// Type Тип блока, всегда “list”.
	Type string `json:"type"`
	// Items Элементы списка.
	Items []RichBlockListItem `json:"items"`
}

// RichBlockBlockQuotation Блочная цитата, соответствующая HTML-тегу `<blockquote>`.
type RichBlockBlockQuotation struct {
	// Type Тип блока, всегда “blockquote”.
	Type string `json:"type"`
	// Blocks Содержание блока.
	Blocks []RichBlock `json:"blocks"`
	// Credit Кредит блока.
	Credit RichText `json:"credit,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockBlockQuotation с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbbq *RichBlockBlockQuotation) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockBlockQuotation: не удалось разобрать union-поле %s: %v."
	type richBlockBlockQuotationAlias RichBlockBlockQuotation
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			Credit json.RawMessage   `json:"credit"`
			*richBlockBlockQuotationAlias
		}{richBlockBlockQuotationAlias: (*richBlockBlockQuotationAlias)(rbbq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		rbbq.Blocks = make([]RichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item RichBlock
			if item, err = unmarshalRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			rbbq.Blocks = append(rbbq.Blocks, item)
		}
	}
	if len(aux.Credit) > 0 {
		if rbbq.Credit, err = unmarshalRichText(aux.Credit); err != nil {
			err = fmt.Errorf(errTemplate, "credit", err)
			return
		}
	}

	return
}

// RichBlockExpandableBlockQuotation Блочная цитата, соответствующая HTML-тегу `<blockquote>` с пользовательским атрибутом `"expandable"`.
type RichBlockExpandableBlockQuotation struct {
	// Type Тип блока, всегда “expandable_blockquote”.
	Type string `json:"type"`
	// Blocks Содержание блока.
	Blocks []RichBlock `json:"blocks"`
	// Credit Кредит блока.
	Credit RichText `json:"credit,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockExpandableBlockQuotation с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbebq *RichBlockExpandableBlockQuotation) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockExpandableBlockQuotation: не удалось разобрать union-поле %s: %v."
	type richBlockExpandableBlockQuotationAlias RichBlockExpandableBlockQuotation
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			Credit json.RawMessage   `json:"credit"`
			*richBlockExpandableBlockQuotationAlias
		}{richBlockExpandableBlockQuotationAlias: (*richBlockExpandableBlockQuotationAlias)(rbebq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		rbebq.Blocks = make([]RichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item RichBlock
			if item, err = unmarshalRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			rbebq.Blocks = append(rbebq.Blocks, item)
		}
	}
	if len(aux.Credit) > 0 {
		if rbebq.Credit, err = unmarshalRichText(aux.Credit); err != nil {
			err = fmt.Errorf(errTemplate, "credit", err)
			return
		}
	}

	return
}

// RichBlockPullQuotation Цитата с центрированным текстом, приблизительно соответствующая HTML-тегу `<aside>`.
type RichBlockPullQuotation struct {
	// Type Тип блока, всегда “pullquote”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
	// Credit Кредит блока.
	Credit RichText `json:"credit,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockPullQuotation с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbpq *RichBlockPullQuotation) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockPullQuotation: не удалось разобрать union-поле %s: %v."
	type richBlockPullQuotationAlias RichBlockPullQuotation
	var (
		aux = struct {
			Text   json.RawMessage `json:"text"`
			Credit json.RawMessage `json:"credit"`
			*richBlockPullQuotationAlias
		}{richBlockPullQuotationAlias: (*richBlockPullQuotationAlias)(rbpq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rbpq.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}
	if len(aux.Credit) > 0 {
		if rbpq.Credit, err = unmarshalRichText(aux.Credit); err != nil {
			err = fmt.Errorf(errTemplate, "credit", err)
			return
		}
	}

	return
}

// RichBlockCollage Коллаж, соответствующий пользовательскому HTML-тегу `<tg-collage>`.
type RichBlockCollage struct {
	// Type Тип блока, всегда “collage”.
	Type string `json:"type"`
	// Blocks Элементы коллажа.
	Blocks []RichBlock `json:"blocks"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockCollage с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbcol *RichBlockCollage) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockCollage: не удалось разобрать union-поле %s: %v."
	type richBlockCollageAlias RichBlockCollage
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			*richBlockCollageAlias
		}{richBlockCollageAlias: (*richBlockCollageAlias)(rbcol)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		rbcol.Blocks = make([]RichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item RichBlock
			if item, err = unmarshalRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			rbcol.Blocks = append(rbcol.Blocks, item)
		}
	}

	return
}

// RichBlockSlideshow Слайд-шоу, соответствующее пользовательскому HTML-тегу `<tg-slideshow>`.
type RichBlockSlideshow struct {
	// Type Тип блока, всегда “slideshow”.
	Type string `json:"type"`
	// Blocks Элементы слайд-шоу.
	Blocks []RichBlock `json:"blocks"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockSlideshow с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbs *RichBlockSlideshow) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockSlideshow: не удалось разобрать union-поле %s: %v."
	type richBlockSlideshowAlias RichBlockSlideshow
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			*richBlockSlideshowAlias
		}{richBlockSlideshowAlias: (*richBlockSlideshowAlias)(rbs)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		rbs.Blocks = make([]RichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item RichBlock
			if item, err = unmarshalRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			rbs.Blocks = append(rbs.Blocks, item)
		}
	}

	return
}

// RichBlockTable Таблица, соответствующая HTML-тегу `<table>`.
type RichBlockTable struct {
	// Type Тип блока, всегда “table”.
	Type string `json:"type"`
	// Cells Ячейки таблицы.
	Cells [][]RichBlockTableCell `json:"cells"`
	// IsBordered Истина, если таблица имеет границы.
	IsBordered bool `json:"is_bordered,omitempty"`
	// IsStriped Истина, если таблица полосатая.
	IsStriped bool `json:"is_striped,omitempty"`
	// IsCompact Истина, если ячейки таблицы имеют меньшие отступы.
	IsCompact bool `json:"is_compact,omitempty"`
	// Caption Подпись таблицы.
	Caption RichText `json:"caption,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockTable с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbt *RichBlockTable) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockTable: не удалось разобрать union-поле %s: %v."
	type richBlockTableAlias RichBlockTable
	var (
		aux = struct {
			Caption json.RawMessage `json:"caption"`
			*richBlockTableAlias
		}{richBlockTableAlias: (*richBlockTableAlias)(rbt)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Caption) > 0 {
		if rbt.Caption, err = unmarshalRichText(aux.Caption); err != nil {
			err = fmt.Errorf(errTemplate, "caption", err)
			return
		}
	}

	return
}

// RichBlockDetails Раскрывающийся блок для показа подробностей, соответствующий HTML-тегу `<details>`.
type RichBlockDetails struct {
	// Type Тип блока, всегда “details”.
	Type string `json:"type"`
	// Summary Всегда показываемое краткое содержание блока.
	Summary RichText `json:"summary"`
	// Blocks Содержание блока.
	Blocks []RichBlock `json:"blocks"`
	// IsOpen Истина, если содержимое блока видно по умолчанию.
	IsOpen bool `json:"is_open,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockDetails с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbdet *RichBlockDetails) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockDetails: не удалось разобрать union-поле %s: %v."
	type richBlockDetailsAlias RichBlockDetails
	var (
		aux = struct {
			Summary json.RawMessage   `json:"summary"`
			Blocks  []json.RawMessage `json:"blocks"`
			*richBlockDetailsAlias
		}{richBlockDetailsAlias: (*richBlockDetailsAlias)(rbdet)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Summary) > 0 {
		if rbdet.Summary, err = unmarshalRichText(aux.Summary); err != nil {
			err = fmt.Errorf(errTemplate, "summary", err)
			return
		}
	}
	if len(aux.Blocks) > 0 {
		rbdet.Blocks = make([]RichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item RichBlock
			if item, err = unmarshalRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			rbdet.Blocks = append(rbdet.Blocks, item)
		}
	}

	return
}

// RichBlockMap Блок с картой, соответствующий пользовательскому HTML-тегу `<tg-map>`.
type RichBlockMap struct {
	// Type Тип блока, всегда “map”.
	Type string `json:"type"`
	// Location Местоположение центра карты.
	Location Location `json:"location"`
	// Zoom Масштаб карты.
	Zoom int64 `json:"zoom"`
	// Width Ожидаемая ширина карты.
	Width int32 `json:"width"`
	// Height Ожидаемая высота карты.
	Height int32 `json:"height"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockButtons Блок со списком кнопок, отображаемых в одном ряду, соответствует пользовательскому HTML-тегу `<tg-button-row>`.
type RichBlockButtons struct {
	// Type Тип блока, всегда “buttons”.
	Type string `json:"type"`
	// Buttons Кнопки.
	Buttons []RichMessageButton `json:"buttons"`
	// Align Горизонтальное выравнивание кнопок. В настоящее время должно быть одним из: “left”, “center” или “right”.
	Align string `json:"align,omitempty"`
}

// RichBlockAnimation Блок с анимацией, соответствующий HTML-тегу `<video>`.
type RichBlockAnimation struct {
	// Type Тип блока, всегда “animation”.
	Type string `json:"type"`
	// Animation Анимация.
	Animation Animation `json:"animation"`
	// HasSpoiler Истина, если предпросмотр медиа закрыт анимацией спойлера.
	HasSpoiler bool `json:"has_spoiler,omitempty"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockAudio Блок с музыкальным файлом, соответствующий HTML-тегу `<audio>`.
type RichBlockAudio struct {
	// Type Тип блока, всегда “audio”.
	Type string `json:"type"`
	// Audio Аудио.
	Audio Audio `json:"audio"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockDocument Блок с обычным файлом, соответствующий пользовательскому HTML-тегу `<tg-document>`.
type RichBlockDocument struct {
	// Type Тип блока, всегда “document”.
	Type string `json:"type"`
	// Document Документ.
	Document Document `json:"document"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockPhoto Блок с фотографией, соответствующий HTML-тегу `<img>`.
type RichBlockPhoto struct {
	// Type Тип блока, всегда “photo”.
	Type string `json:"type"`
	// Photo Доступные размеры фотографии.
	Photo []PhotoSize `json:"photo"`
	// HasSpoiler Истина, если предпросмотр медиа закрыт анимацией спойлера.
	HasSpoiler bool `json:"has_spoiler,omitempty"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockVideo Блок с видео, соответствующий HTML-тегу `<video>`.
type RichBlockVideo struct {
	// Type Тип блока, всегда “video”.
	Type string `json:"type"`
	// Video Видео.
	Video Video `json:"video"`
	// HasSpoiler Истина, если предпросмотр медиа закрыт анимацией спойлера.
	HasSpoiler bool `json:"has_spoiler,omitempty"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockVoiceNote Блок с голосовым сообщением, соответствующий HTML-тегу `<audio>`.
type RichBlockVoiceNote struct {
	// Type Тип блока, всегда “voice_note”.
	Type string `json:"type"`
	// VoiceNote Голосовое сообщение.
	VoiceNote Voice `json:"voice_note"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// RichBlockThinking Блок с заполнителем «Thinking…», соответствующий пользовательскому HTML-тегу `<tg-thinking>`.
type RichBlockThinking struct {
	// Type Тип блока, всегда “thinking”.
	Type string `json:"type"`
	// Text Текст блока. См. https://t.me/addemoji/AIActions с примерами пользовательских эмодзи.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта RichBlockThinking с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (rbth *RichBlockThinking) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockThinking: не удалось разобрать union-поле %s: %v."
	type richBlockThinkingAlias RichBlockThinking
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richBlockThinkingAlias
		}{richBlockThinkingAlias: (*richBlockThinkingAlias)(rbth)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rbth.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichBlockCaption Подпись блока с форматированием rich.
type RichBlockCaption struct {
	// Text Подпись блока.
	Text RichText `json:"text"`
	// Credit Кредит блока, соответствующий тегу HTML <cite>.
	Credit RichText `json:"credit,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockCaption с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (rbc *RichBlockCaption) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockCaption: не удалось разобрать union-поле %s: %v."
	type richBlockCaptionAlias RichBlockCaption
	var (
		aux = struct {
			Text   json.RawMessage `json:"text"`
			Credit json.RawMessage `json:"credit"`
			*richBlockCaptionAlias
		}{richBlockCaptionAlias: (*richBlockCaptionAlias)(rbc)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rbc.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}
	if len(aux.Credit) > 0 {
		if rbc.Credit, err = unmarshalRichText(aux.Credit); err != nil {
			err = fmt.Errorf(errTemplate, "credit", err)
			return
		}
	}

	return
}

// RichBlockTableCell Ячейка таблицы.
type RichBlockTableCell struct {
	// Text Текст в ячейке. Если не указан, ячейка невидима.
	Text RichText `json:"text,omitempty"`
	// IsHeader Истина, если ячейка является ячейкой заголовка.
	IsHeader bool `json:"is_header,omitempty"`
	// Colspan Число столбцов, занимаемых ячейкой, если оно больше 1.
	Colspan int64 `json:"colspan,omitempty"`
	// Rowspan Число строк, занимаемых ячейкой, если оно больше 1.
	Rowspan int64 `json:"rowspan,omitempty"`
	// Align Горизонтальное выравнивание содержимого ячейки. В настоящее время должно быть одним из: “left”, “center” или “right”.
	Align string `json:"align"`
	// Valign Вертикальное выравнивание содержимого ячейки. В настоящее время должно быть одним из значений “top”, “middle” или “bottom”.
	Valign string `json:"valign"`
}

// UnmarshalJSON Десериализация объекта RichBlockTableCell с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (rbtc *RichBlockTableCell) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockTableCell: не удалось разобрать union-поле %s: %v."
	type richBlockTableCellAlias RichBlockTableCell
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*richBlockTableCellAlias
		}{richBlockTableCellAlias: (*richBlockTableCellAlias)(rbtc)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if rbtc.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// RichBlockListItem Элемент списка.
type RichBlockListItem struct {
	// Label Метка элемента.
	Label string `json:"label"`
	// Blocks Содержимое элемента.
	Blocks []RichBlock `json:"blocks"`
	// HasCheckbox Истина, если элемент имеет флажок.
	HasCheckbox bool `json:"has_checkbox,omitempty"`
	// IsChecked Истина, если элемент имеет отмеченный флажок.
	IsChecked bool `json:"is_checked,omitempty"`
	// Value Для упорядоченных списков — числовое значение метки элемента.
	Value int64 `json:"value,omitempty"`
	// Type Для упорядоченных списков — тип метки элемента; одно из: “a”, “A”, “i”, “I” или “1”.
	Type string `json:"type,omitempty"`
}

// UnmarshalJSON Десериализация объекта RichBlockListItem с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (rbli *RichBlockListItem) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "RichBlockListItem: не удалось разобрать union-поле %s: %v."
	type richBlockListItemAlias RichBlockListItem
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			*richBlockListItemAlias
		}{richBlockListItemAlias: (*richBlockListItemAlias)(rbli)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		rbli.Blocks = make([]RichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item RichBlock
			if item, err = unmarshalRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			rbli.Blocks = append(rbli.Blocks, item)
		}
	}

	return
}
