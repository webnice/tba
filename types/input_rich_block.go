package types

import (
	"encoding/json"
	"fmt"
)

// InputRichBlockParagraph Текстовый абзац, соответствующий HTML-тегу `<p>`.
type InputRichBlockParagraph struct {
	// Type Тип блока, всегда “paragraph”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockParagraph с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbp *InputRichBlockParagraph) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockParagraph: не удалось разобрать union-поле %s: %v."
	type inputRichBlockParagraphAlias InputRichBlockParagraph
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*inputRichBlockParagraphAlias
		}{inputRichBlockParagraphAlias: (*inputRichBlockParagraphAlias)(irbp)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if irbp.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// InputRichBlockSectionHeading Заголовок раздела, соответствующий HTML-тегам `<h1>`, `<h2>`, `<h3>`, `<h4>`, `<h5>` или `<h6>`.
type InputRichBlockSectionHeading struct {
	// Type Тип блока, всегда “heading”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
	// Size Относительный размер шрифта текста; 1-6, 1 — самый большой, 6 — самый маленький.
	Size int64 `json:"size"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockSectionHeading с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbsh *InputRichBlockSectionHeading) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockSectionHeading: не удалось разобрать union-поле %s: %v."
	type inputRichBlockSectionHeadingAlias InputRichBlockSectionHeading
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*inputRichBlockSectionHeadingAlias
		}{inputRichBlockSectionHeadingAlias: (*inputRichBlockSectionHeadingAlias)(irbsh)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if irbsh.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// InputRichBlockPreformatted Предварительно отформатированный текстовый блок, соответствующий вложенным HTML-тегам `<pre>` и `<code>`.
type InputRichBlockPreformatted struct {
	// Type Тип блока, всегда “pre”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
	// Language Язык программирования текста.
	Language string `json:"language,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockPreformatted с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbpre *InputRichBlockPreformatted) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockPreformatted: не удалось разобрать union-поле %s: %v."
	type inputRichBlockPreformattedAlias InputRichBlockPreformatted
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*inputRichBlockPreformattedAlias
		}{inputRichBlockPreformattedAlias: (*inputRichBlockPreformattedAlias)(irbpre)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if irbpre.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// InputRichBlockFooter Колонтитул, соответствующий HTML-тегу `<footer>`.
type InputRichBlockFooter struct {
	// Type Тип блока, всегда “footer”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockFooter с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbf *InputRichBlockFooter) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockFooter: не удалось разобрать union-поле %s: %v."
	type inputRichBlockFooterAlias InputRichBlockFooter
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*inputRichBlockFooterAlias
		}{inputRichBlockFooterAlias: (*inputRichBlockFooterAlias)(irbf)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if irbf.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// InputRichBlockDivider Разделитель, соответствующий HTML-тегу `<hr/>`.
type InputRichBlockDivider struct {
	// Type Тип блока, всегда “divider”.
	Type string `json:"type"`
}

// InputRichBlockMathematicalExpression Блок с математическим выражением в формате LaTeX, соответствующий пользовательскому HTML-тегу `<tg-math-block>`.
type InputRichBlockMathematicalExpression struct {
	// Type Тип блока, всегда “mathematical_expression”.
	Type string `json:"type"`
	// Expression Математическое выражение в формате LaTeX.
	Expression string `json:"expression"`
}

// InputRichBlockAnchor Блок с якорем, соответствующий HTML-тегу `<a>` с атрибутом `name`.
type InputRichBlockAnchor struct {
	// Type Тип блока, всегда “anchor”.
	Type string `json:"type"`
	// Name Имя якоря.
	Name string `json:"name"`
}

// InputRichBlockList Список блоков, соответствующий HTML-тегу `<ul>` или `<ol>` с несколькими вложенными тегами `<li>`.
type InputRichBlockList struct {
	// Type Тип блока, всегда “list”.
	Type string `json:"type"`
	// Items Элементы списка.
	Items []InputRichBlockListItem `json:"items"`
}

// InputRichBlockBlockQuotation Блочная цитата, соответствующая HTML-тегу `<blockquote>`.
type InputRichBlockBlockQuotation struct {
	// Type Тип блока, всегда “blockquote”.
	Type string `json:"type"`
	// Blocks Содержание блока.
	Blocks []InputRichBlock `json:"blocks"`
	// Credit Кредит блока.
	Credit RichText `json:"credit,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockBlockQuotation с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbbq *InputRichBlockBlockQuotation) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockBlockQuotation: не удалось разобрать union-поле %s: %v."
	type inputRichBlockBlockQuotationAlias InputRichBlockBlockQuotation
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			Credit json.RawMessage   `json:"credit"`
			*inputRichBlockBlockQuotationAlias
		}{inputRichBlockBlockQuotationAlias: (*inputRichBlockBlockQuotationAlias)(irbbq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		irbbq.Blocks = make([]InputRichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item InputRichBlock
			if item, err = unmarshalInputRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			irbbq.Blocks = append(irbbq.Blocks, item)
		}
	}
	if len(aux.Credit) > 0 {
		if irbbq.Credit, err = unmarshalRichText(aux.Credit); err != nil {
			err = fmt.Errorf(errTemplate, "credit", err)
			return
		}
	}

	return
}

// InputRichBlockExpandableBlockQuotation Блочная цитата, соответствующая HTML-тегу `<blockquote>` с пользовательским атрибутом `"expandable"`.
type InputRichBlockExpandableBlockQuotation struct {
	// Type Тип блока, всегда “expandable_blockquote”.
	Type string `json:"type"`
	// Blocks Содержание блока.
	Blocks []InputRichBlock `json:"blocks"`
	// Credit Кредит блока.
	Credit RichText `json:"credit,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockExpandableBlockQuotation с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbebq *InputRichBlockExpandableBlockQuotation) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockExpandableBlockQuotation: не удалось разобрать union-поле %s: %v."
	type inputRichBlockExpandableBlockQuotationAlias InputRichBlockExpandableBlockQuotation
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			Credit json.RawMessage   `json:"credit"`
			*inputRichBlockExpandableBlockQuotationAlias
		}{inputRichBlockExpandableBlockQuotationAlias: (*inputRichBlockExpandableBlockQuotationAlias)(irbebq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		irbebq.Blocks = make([]InputRichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item InputRichBlock
			if item, err = unmarshalInputRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			irbebq.Blocks = append(irbebq.Blocks, item)
		}
	}
	if len(aux.Credit) > 0 {
		if irbebq.Credit, err = unmarshalRichText(aux.Credit); err != nil {
			err = fmt.Errorf(errTemplate, "credit", err)
			return
		}
	}

	return
}

// InputRichBlockPullQuotation Цитата с центрированным текстом, приблизительно соответствующая HTML-тегу `<aside>`.
type InputRichBlockPullQuotation struct {
	// Type Тип блока, всегда “pullquote”.
	Type string `json:"type"`
	// Text Текст блока.
	Text RichText `json:"text"`
	// Credit Кредит блока.
	Credit RichText `json:"credit,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockPullQuotation с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbpq *InputRichBlockPullQuotation) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockPullQuotation: не удалось разобрать union-поле %s: %v."
	type inputRichBlockPullQuotationAlias InputRichBlockPullQuotation
	var (
		aux = struct {
			Text   json.RawMessage `json:"text"`
			Credit json.RawMessage `json:"credit"`
			*inputRichBlockPullQuotationAlias
		}{inputRichBlockPullQuotationAlias: (*inputRichBlockPullQuotationAlias)(irbpq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if irbpq.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}
	if len(aux.Credit) > 0 {
		if irbpq.Credit, err = unmarshalRichText(aux.Credit); err != nil {
			err = fmt.Errorf(errTemplate, "credit", err)
			return
		}
	}

	return
}

// InputRichBlockCollage Коллаж, соответствующий пользовательскому HTML-тегу `<tg-collage>`.
type InputRichBlockCollage struct {
	// Type Тип блока, всегда “collage”.
	Type string `json:"type"`
	// Blocks Элементы коллажа.
	Blocks []InputRichBlock `json:"blocks"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockCollage с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbcol *InputRichBlockCollage) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockCollage: не удалось разобрать union-поле %s: %v."
	type inputRichBlockCollageAlias InputRichBlockCollage
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			*inputRichBlockCollageAlias
		}{inputRichBlockCollageAlias: (*inputRichBlockCollageAlias)(irbcol)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		irbcol.Blocks = make([]InputRichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item InputRichBlock
			if item, err = unmarshalInputRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			irbcol.Blocks = append(irbcol.Blocks, item)
		}
	}

	return
}

// InputRichBlockSlideshow Слайд-шоу, соответствующее пользовательскому HTML-тегу `<tg-slideshow>`.
type InputRichBlockSlideshow struct {
	// Type Тип блока, всегда “slideshow”.
	Type string `json:"type"`
	// Blocks Элементы слайд-шоу.
	Blocks []InputRichBlock `json:"blocks"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockSlideshow с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbs *InputRichBlockSlideshow) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockSlideshow: не удалось разобрать union-поле %s: %v."
	type inputRichBlockSlideshowAlias InputRichBlockSlideshow
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			*inputRichBlockSlideshowAlias
		}{inputRichBlockSlideshowAlias: (*inputRichBlockSlideshowAlias)(irbs)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		irbs.Blocks = make([]InputRichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item InputRichBlock
			if item, err = unmarshalInputRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			irbs.Blocks = append(irbs.Blocks, item)
		}
	}

	return
}

// InputRichBlockTable Таблица, соответствующая HTML-тегу `<table>`.
type InputRichBlockTable struct {
	// Type Тип блока, всегда “table”.
	Type string `json:"type"`
	// Cells Ячейки таблицы.
	Cells [][]RichBlockTableCell `json:"cells"`
	// IsBordered Передайте Истина, если таблица имеет границы.
	IsBordered bool `json:"is_bordered,omitempty"`
	// IsStriped Передайте Истина, если таблица полосатая.
	IsStriped bool `json:"is_striped,omitempty"`
	// IsCompact Передайте Истина, если ячейки таблицы должны иметь меньшие отступы.
	IsCompact bool `json:"is_compact,omitempty"`
	// Caption Подпись таблицы.
	Caption RichText `json:"caption,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockTable с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbt *InputRichBlockTable) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockTable: не удалось разобрать union-поле %s: %v."
	type inputRichBlockTableAlias InputRichBlockTable
	var (
		aux = struct {
			Caption json.RawMessage `json:"caption"`
			*inputRichBlockTableAlias
		}{inputRichBlockTableAlias: (*inputRichBlockTableAlias)(irbt)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Caption) > 0 {
		if irbt.Caption, err = unmarshalRichText(aux.Caption); err != nil {
			err = fmt.Errorf(errTemplate, "caption", err)
			return
		}
	}

	return
}

// InputRichBlockDetails Раскрывающийся блок для показа подробностей, соответствующий HTML-тегу `<details>`.
type InputRichBlockDetails struct {
	// Type Тип блока, всегда “details”.
	Type string `json:"type"`
	// Summary Всегда показываемое краткое содержание блока.
	Summary RichText `json:"summary"`
	// Blocks Содержание блока.
	Blocks []InputRichBlock `json:"blocks"`
	// IsOpen Передайте Истина, если содержимое блока видно по умолчанию.
	IsOpen bool `json:"is_open,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockDetails с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbdet *InputRichBlockDetails) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockDetails: не удалось разобрать union-поле %s: %v."
	type inputRichBlockDetailsAlias InputRichBlockDetails
	var (
		aux = struct {
			Summary json.RawMessage   `json:"summary"`
			Blocks  []json.RawMessage `json:"blocks"`
			*inputRichBlockDetailsAlias
		}{inputRichBlockDetailsAlias: (*inputRichBlockDetailsAlias)(irbdet)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Summary) > 0 {
		if irbdet.Summary, err = unmarshalRichText(aux.Summary); err != nil {
			err = fmt.Errorf(errTemplate, "summary", err)
			return
		}
	}
	if len(aux.Blocks) > 0 {
		irbdet.Blocks = make([]InputRichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item InputRichBlock
			if item, err = unmarshalInputRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			irbdet.Blocks = append(irbdet.Blocks, item)
		}
	}

	return
}

// InputRichBlockMap Блок с картой, соответствующий пользовательскому HTML-тегу `<tg-map>`. Сумма ширины и высоты карты не должна превышать 10000.
type InputRichBlockMap struct {
	// Type Тип блока, всегда “map”.
	Type string `json:"type"`
	// Location Местоположение центра карты.
	Location Location `json:"location"`
	// Zoom Масштаб карты; 0–24.
	Zoom int64 `json:"zoom,omitempty"`
	// Width Ширина карты; 0–10000.
	Width int32 `json:"width,omitempty"`
	// Height Высота карты; 0–10000.
	Height int32 `json:"height,omitempty"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockButtons Блок со списком кнопок, отображаемых в одном ряду, соответствует пользовательскому HTML-тегу `<tg-button-row>`.
type InputRichBlockButtons struct {
	// Type Тип блока, всегда “buttons”.
	Type string `json:"type"`
	// Buttons Список из 1–8 кнопок для отправки.
	Buttons []RichMessageButton `json:"buttons"`
	// Align Горизонтальное выравнивание кнопок; одно из: “left”, “center” или “right”.
	Align string `json:"align,omitempty"`
}

// InputRichBlockAnimation Блок с анимацией, соответствующий HTML-тегу `<video>`.
type InputRichBlockAnimation struct {
	// Type Тип блока, всегда “animation”.
	Type string `json:"type"`
	// Animation Анимация. Подпись игнорируется.
	Animation InputMediaAnimation `json:"animation"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockAudio Блок с музыкальным файлом, соответствующий HTML-тегу `<audio>`.
type InputRichBlockAudio struct {
	// Type Тип блока, всегда “audio”.
	Type string `json:"type"`
	// Audio Аудио. Подпись игнорируется.
	Audio InputMediaAudio `json:"audio"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockDocument Блок с обычным файлом, соответствующий пользовательскому HTML-тегу `<tg-document>`.
type InputRichBlockDocument struct {
	// Type Тип блока, всегда “document”.
	Type string `json:"type"`
	// Document Документ. Подпись игнорируется.
	Document InputMediaDocument `json:"document"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockPhoto Блок с фотографией, соответствующий HTML-тегу `<img>`.
type InputRichBlockPhoto struct {
	// Type Тип блока, всегда “photo”.
	Type string `json:"type"`
	// Photo Фото. Подпись игнорируется.
	Photo InputMediaPhoto `json:"photo"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockVideo Блок с видео, соответствующий HTML-тегу `<video>`.
type InputRichBlockVideo struct {
	// Type Тип блока, всегда “video”.
	Type string `json:"type"`
	// Video Видео. Подпись игнорируется.
	Video InputMediaVideo `json:"video"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockVoiceNote Блок с голосовым сообщением, соответствующий HTML-тегу `<audio>`.
type InputRichBlockVoiceNote struct {
	// Type Тип блока, всегда “voice_note”.
	Type string `json:"type"`
	// VoiceNote Голосовое сообщение. Подпись игнорируется.
	VoiceNote InputMediaVoiceNote `json:"voice_note"`
	// Caption Подпись блока.
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

// InputRichBlockThinking Блок с заполнителем «Thinking…», соответствующий пользовательскому HTML-тегу `<tg-thinking>`.
type InputRichBlockThinking struct {
	// Type Тип блока, всегда “thinking”.
	Type string `json:"type"`
	// Text Текст блока. См. https://t.me/addemoji/AIActions с примерами пользовательских эмодзи.
	Text RichText `json:"text"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockThinking с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (irbth *InputRichBlockThinking) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockThinking: не удалось разобрать union-поле %s: %v."
	type inputRichBlockThinkingAlias InputRichBlockThinking
	var (
		aux = struct {
			Text json.RawMessage `json:"text"`
			*inputRichBlockThinkingAlias
		}{inputRichBlockThinkingAlias: (*inputRichBlockThinkingAlias)(irbth)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Text) > 0 {
		if irbth.Text, err = unmarshalRichText(aux.Text); err != nil {
			err = fmt.Errorf(errTemplate, "text", err)
			return
		}
	}

	return
}

// InputRichBlockListItem Элемент списка для отправки.
type InputRichBlockListItem struct {
	// Blocks Содержимое элемента.
	Blocks []InputRichBlock `json:"blocks"`
	// HasCheckbox Передайте Истина, если у элемента есть флажок.
	HasCheckbox bool `json:"has_checkbox,omitempty"`
	// IsChecked Передайте Истина, если у элемента отмеченный флажок.
	IsChecked bool `json:"is_checked,omitempty"`
	// Value Для упорядоченных списков — числовое значение метки элемента.
	Value int64 `json:"value,omitempty"`
	// Type Для упорядоченных списков — тип метки элемента; одно из: “a”, “A”, “i”, “I” или “1”.
	Type string `json:"type,omitempty"`
}

// UnmarshalJSON Десериализация объекта InputRichBlockListItem с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (irli *InputRichBlockListItem) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "InputRichBlockListItem: не удалось разобрать union-поле %s: %v."
	type inputRichBlockListItemAlias InputRichBlockListItem
	var (
		aux = struct {
			Blocks []json.RawMessage `json:"blocks"`
			*inputRichBlockListItemAlias
		}{inputRichBlockListItemAlias: (*inputRichBlockListItemAlias)(irli)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Blocks) > 0 {
		irli.Blocks = make([]InputRichBlock, 0, len(aux.Blocks))
		for _, raw := range aux.Blocks {
			var item InputRichBlock
			if item, err = unmarshalInputRichBlock(raw); err != nil {
				err = fmt.Errorf(errTemplate, "blocks", err)
				return
			}
			irli.Blocks = append(irli.Blocks, item)
		}
	}

	return
}
