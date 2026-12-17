package types

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Описание семейства union-типов с дискриминатором для тестирования разбора.
type unionDiscFamily struct {
	name      string
	field     string
	unmarshal func([]byte) (any, error)
	variants  map[string]func() any
}

// TestUnionDiscriminatedFamilies Проверяет разбор всех вариантов union-типов
// с дискриминатором и все ветки ошибок.
func TestUnionDiscriminatedFamilies(t *testing.T) {
	const (
		tplValid      = "%s/%s: неожиданная ошибка разбора: %v."
		tplWrongType  = "%s/%s: ожидался тип %T, получен %T."
		tplWantErr    = "%s: ожидалась ошибка разбора %s, ошибки нет."
		tplMarkerMiss = "%s/%s: маркерный метод не вызван."
	)

	var (
		families []unionDiscFamily
		data     string
		want     any
		got      any
		field    string
		err      error
	)

	families = []unionDiscFamily{
		{"ChatMember", "status", func(b []byte) (any, error) { return unmarshalChatMember(b) }, mapVariants(chatMemberVariants)},
		{"ReactionType", "type", func(b []byte) (any, error) { return unmarshalReactionType(b) }, mapVariants(reactionTypeVariants)},
		{"MessageOrigin", "type", func(b []byte) (any, error) { return unmarshalMessageOrigin(b) }, mapVariants(messageOriginVariants)},
		{"PaidMedia", "type", func(b []byte) (any, error) { return unmarshalPaidMedia(b) }, mapVariants(paidMediaVariants)},
		{"BackgroundFill", "type", func(b []byte) (any, error) { return unmarshalBackgroundFill(b) }, mapVariants(backgroundFillVariants)},
		{"BackgroundType", "type", func(b []byte) (any, error) { return unmarshalBackgroundType(b) }, mapVariants(backgroundTypeVariants)},
		{"InputMedia", "type", func(b []byte) (any, error) { return unmarshalInputMedia(b) }, mapVariants(inputMediaVariants)},
		{"OwnedGift", "type", func(b []byte) (any, error) { return unmarshalOwnedGift(b) }, mapVariants(ownedGiftVariants)},
		{"TransactionPartner", "type", func(b []byte) (any, error) { return unmarshalTransactionPartner(b) }, mapVariants(transactionPartnerVariants)},
		{"MenuButton", "type", func(b []byte) (any, error) { return unmarshalMenuButton(b) }, mapVariants(menuButtonVariants)},
		{"ChatBoostSource", "source", func(b []byte) (any, error) { return unmarshalChatBoostSource(b) }, mapVariants(chatBoostSourceVariants)},
		{"RevenueWithdrawalState", "type", func(b []byte) (any, error) { return unmarshalRevenueWithdrawalState(b) }, mapVariants(revenueWithdrawalStateVariants)},
		{"StoryAreaType", "type", func(b []byte) (any, error) { return unmarshalStoryAreaType(b) }, mapVariants(storyAreaTypeVariants)},
		{"RichText", "type", func(b []byte) (any, error) { return unmarshalRichText(b) }, mapVariants(richTextVariants)},
		{"RichBlock", "type", func(b []byte) (any, error) { return unmarshalRichBlock(b) }, mapVariants(richBlockVariants)},
		{"InputRichBlock", "type", func(b []byte) (any, error) { return unmarshalInputRichBlock(b) }, mapVariants(inputRichBlockVariants)},
		{"WidgetQueryType", "type", func(b []byte) (any, error) { return unmarshalWidgetQueryType(b) }, mapVariants(widgetQueryTypeVariants)},
		{"ChatShareTheme", "type", func(b []byte) (any, error) { return unmarshalChatShareTheme(b) }, mapVariants(chatShareThemeVariants)},
		{"EmojiType", "type", func(b []byte) (any, error) { return unmarshalEmojiType(b) }, mapVariants(emojiTypeVariants)},
	}
	for _, fam := range families {
		t.Run(fam.name, func(t *testing.T) {
			badList := []string{"{bad", "null", `{}`, fmt.Sprintf(`{%q:123}`, fam.field), fmt.Sprintf(`{%q:"unknown"}`, fam.field)}
			// Пустой массив [] является валидным RichTextArray, для остальных семейств — ошибкой.
			if fam.name != "RichText" {
				badList = append(badList, "[]")
			}
			for disc, create := range fam.variants {
				want = create()
				// Вызов маркерного метода варианта.
				if !touchUnionMarker(want) {
					t.Errorf(tplMarkerMiss, fam.name, disc)
				}
				// Успешный разбор варианта с минимальным набором полей.
				data = fmt.Sprintf(`{%q:%q}`, fam.field, disc)
				if got, err = fam.unmarshal([]byte(data)); err != nil {
					t.Errorf(tplValid, fam.name, disc, err)
					continue
				}
				if reflect.TypeOf(got) != reflect.TypeOf(want) {
					t.Errorf(tplWrongType, fam.name, disc, want, got)
				}
				// Ошибка внутреннего разбора полей варианта (неверный тип строкового поля).
				if field = firstStringField(reflect.TypeOf(want)); field != "" && field != fam.field {
					data = fmt.Sprintf(`{%q:%q,%q:123}`, fam.field, disc, field)
					if _, err = fam.unmarshal([]byte(data)); err == nil {
						t.Errorf(tplWantErr, fam.name, "неверный тип поля")
					}
				}
			}
			// Общие ошибки: битый JSON, не объект, нет дискриминатора, неверный тип дискриминатора, неизвестный вариант.
			for _, bad := range badList {
				if _, err = fam.unmarshal([]byte(bad)); err == nil {
					t.Errorf(tplWantErr, fam.name, bad)
				}
			}
		})
	}
}

// TestUnionKeyFamilies Проверяет union-типы без дискриминатора (разбор по наличию ключа).
func TestUnionKeyFamilies(t *testing.T) {
	const (
		tplValid   = "%s: неожиданная ошибка разбора: %v."
		tplWantErr = "%s: ожидалась ошибка разбора %s, ошибки нет."
	)

	var (
		imcCases []struct {
			key  string
			data string
		}
		rmCases []struct {
			key  string
			data string
		}
	)

	imcCases = []struct {
		key  string
		data string
	}{
		{"message_text", `{"message_text":"привет"}`},
		{"prices", `{"title":"t","description":"d","payload":"p","prices":[]}`},
		{"address", `{"latitude":1.5,"longitude":2.5,"title":"t","address":"a"}`},
		{"latitude", `{"latitude":1.5,"longitude":2.5}`},
		{"phone_number", `{"phone_number":"+100","first_name":"f"}`},
	}
	for _, tc := range imcCases {
		got, err := unmarshalInputMessageContent([]byte(tc.data))
		if err != nil {
			t.Errorf(tplValid, tc.key, err)
			continue
		}
		touchUnionMarker(got)
	}
	for _, bad := range []string{"{bad", `{}`, `{"message_text":123}`} {
		if _, err := unmarshalInputMessageContent([]byte(bad)); err == nil {
			t.Errorf(tplWantErr, "InputMessageContent", bad)
		}
	}
	rmCases = []struct {
		key  string
		data string
	}{
		{"inline_keyboard", `{"inline_keyboard":[]}`},
		{"keyboard", `{"keyboard":[]}`},
		{"remove_keyboard", `{"remove_keyboard":true}`},
		{"force_reply", `{"force_reply":true}`},
	}
	for _, tc := range rmCases {
		got, err := unmarshalReplyMarkup([]byte(tc.data))
		if err != nil {
			t.Errorf(tplValid, tc.key, err)
			continue
		}
		touchUnionMarker(got)
	}
	for _, bad := range []string{"{bad", `{}`, `{"force_reply":"yes"}`} {
		if _, err := unmarshalReplyMarkup([]byte(bad)); err == nil {
			t.Errorf(tplWantErr, "ReplyMarkup", bad)
		}
	}
}

// TestUnionInputOnlyMarkers Проверяет маркерные методы входных union-типов без десериализации.
func TestUnionInputOnlyMarkers(t *testing.T) {
	const tplMiss = "Маркерный метод для %T не вызван."

	var samples []any

	samples = []any{
		BotCommandScopeDefault{}, BotCommandScopeAllPrivateChats{}, BotCommandScopeAllGroupChats{},
		BotCommandScopeAllChatAdministrators{}, BotCommandScopeChat{}, BotCommandScopeChatAdministrators{}, BotCommandScopeChatMember{},
		InlineQueryResultArticle{}, InlineQueryResultPhoto{}, InlineQueryResultGif{}, InlineQueryResultMpeg4Gif{},
		InlineQueryResultVideo{}, InlineQueryResultAudio{}, InlineQueryResultVoice{}, InlineQueryResultDocument{},
		InlineQueryResultLocation{}, InlineQueryResultVenue{}, InlineQueryResultContact{}, InlineQueryResultGame{},
		InlineQueryResultCachedPhoto{}, InlineQueryResultCachedGif{}, InlineQueryResultCachedMpeg4Gif{},
		InlineQueryResultCachedSticker{}, InlineQueryResultCachedDocument{}, InlineQueryResultCachedVideo{},
		InlineQueryResultCachedVoice{}, InlineQueryResultCachedAudio{},
		InputStoryContentPhoto{}, InputStoryContentVideo{},
		InputProfilePhotoStatic{}, InputProfilePhotoAnimated{},
		InputPaidMediaPhoto{}, InputPaidMediaVideo{}, InputPaidMediaLivePhoto{},
		PassportElementErrorDataField{}, PassportElementErrorFrontSide{}, PassportElementErrorReverseSide{},
		PassportElementErrorSelfie{}, PassportElementErrorFile{}, PassportElementErrorFiles{},
		PassportElementErrorTranslationFile{}, PassportElementErrorTranslationFiles{}, PassportElementErrorUnspecified{},
		InputMediaVoiceNote{}, InputMediaLivePhoto{}, InputMediaLocation{}, InputMediaVenue{}, InputMediaLink{}, InputMediaSticker{},
	}
	for _, s := range samples {
		if !touchUnionMarker(s) {
			t.Errorf(tplMiss, s)
		}
	}
}

// TestRichTextForms Проверяет все формы представления RichText: строку, массив и объект.
func TestRichTextForms(t *testing.T) {
	const (
		tplFatalParse = "RichTextArray: неожиданная ошибка: %v."
		tplWrongType  = "Ожидался тип %T, получен %T."
		tplWantErr    = "RichText: ожидалась ошибка разбора %s."
	)

	var (
		arr RichTextArray
		got RichText
		err error
	)

	// Строка обычного текста.
	if got, err = unmarshalRichText([]byte(`"просто текст"`)); err != nil {
		t.Fatalf(tplFatalParse, err)
	}
	if tt, ok := got.(*RichTextText); !ok || tt.Text != "просто текст" || tt.Type != "text" {
		t.Errorf(tplWrongType, &RichTextText{}, got)
	}
	// Массив элементов: объект, строка и вложенный массив.
	if got, err = unmarshalRichText([]byte(`[{"type":"bold","text":"жирный"},"строка",[{"type":"italic","text":"курсив"}]]`)); err != nil {
		t.Fatalf(tplFatalParse, err)
	}
	if arr, ok := got.(RichTextArray); !ok || len(arr) != 3 {
		t.Errorf(tplWrongType, RichTextArray{}, got)
	}
	// Прямой разбор RichTextArray и пустой массив.
	if err = json.Unmarshal([]byte(`["текст",{"type":"code","text":"x"}]`), &arr); err != nil {
		t.Fatalf(tplFatalParse, err)
	}
	touchUnionMarker(arr)
	if err = json.Unmarshal([]byte(`[]`), &arr); err != nil || len(arr) != 0 {
		t.Fatalf(tplFatalParse, err)
	}
	// Текстовое поле RichTextBold как строка.
	var bold RichTextBold
	if err = json.Unmarshal([]byte(`{"type":"bold","text":"текст"}`), &bold); err != nil {
		t.Fatalf(tplFatalParse, err)
	}
	// Ошибки всех форм.
	for _, bad := range []string{"", "{bad", "[{bad]", `[{"unknown":1}]`, `{"type":"bold","text":123}`, `"unterminated`} {
		if _, err = unmarshalRichText([]byte(bad)); err == nil {
			t.Errorf(tplWantErr, bad)
		}
	}
	// Прямой вызов UnmarshalJSON с битым JSON (json.Unmarshal отклоняет синтаксис до вызова метода).
	if err = arr.UnmarshalJSON([]byte(`{bad`)); err == nil {
		t.Errorf(tplWantErr, "RichTextArray битый JSON")
	}
	// Экспортируемые обёртки разбора union-ответов.
	if _, err = UnmarshalChatMember([]byte(`{"status":"member","user":{"id":1,"is_bot":false,"first_name":"u"}}`)); err != nil {
		t.Errorf(tplFatalParse, err)
	}
	if _, err = UnmarshalMenuButton([]byte(`{"type":"commands"}`)); err != nil {
		t.Errorf(tplFatalParse, err)
	}
}

// TestMaybeInaccessibleMessage Проверяет разбор доступного и недоступного сообщения.
func TestMaybeInaccessibleMessage(t *testing.T) {
	const (
		tplWrongType = "Ожидался тип %T, получен %T."
		tplWantErr   = "MaybeInaccessibleMessage: ожидалась ошибка разбора %s."
		tplFatalDec  = "unmarshalMaybeInaccessibleMessage() вернул ошибку: %v."
	)

	var (
		cases []struct {
			data string
			want any
		}
		err error
	)

	cases = []struct {
		data string
		want any
	}{
		{`{"message_id":1,"date":0,"chat":{"id":1,"type":"private"}}`, InaccessibleMessage{}},
		{`{"message_id":1,"date":1700000000,"chat":{"id":1,"type":"private"}}`, Message{}},
	}
	for _, tc := range cases {
		got, err := unmarshalMaybeInaccessibleMessage([]byte(tc.data))
		if err != nil {
			t.Errorf(tplFatalDec, err)
			continue
		}
		touchUnionMarker(got)
		if reflect.TypeOf(got) != reflect.TypeOf(tc.want) {
			t.Errorf(tplWrongType, tc.want, got)
		}
	}
	for _, bad := range []string{"{bad", `{"date":0,"chat":"bad"}`, `{"date":1,"chat":"bad"}`} {
		if _, err = unmarshalMaybeInaccessibleMessage([]byte(bad)); err == nil {
			t.Errorf(tplWantErr, bad)
		}
	}
}

// mapVariants Приводит типизированную карту вариантов к общему виду.
func mapVariants[T any](src map[string]func() T) (ret map[string]func() any) {
	ret = make(map[string]func() any, len(src))
	for k, fn := range src {
		ret[k] = func() any { return fn() }
	}

	return
}

// firstStringField Возвращает json-имя первого строкового поля структуры.
func firstStringField(rt reflect.Type) (ret string) {
	var (
		field reflect.StructField
		n     int
	)

	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	for n = range rt.NumField() {
		field = rt.Field(n)
		if field.Type.Kind() == reflect.String {
			return strings.Split(field.Tag.Get("json"), ",")[0]
		}
	}

	return ""
}

// Вызов связанного метода без инлайнинга, чтобы выполнилось тело пустого маркерного метода.
//
//go:noinline
func invokeMarker(fn func()) {
	fn()
}

// Вызов маркерного метода union-интерфейса для значения v.
func touchUnionMarker(v any) (ret bool) {
	switch u := v.(type) {
	case ChatMember:
		invokeMarker(u.chatMemberUnion)
	case ReactionType:
		invokeMarker(u.reactionTypeUnion)
	case MessageOrigin:
		invokeMarker(u.messageOriginUnion)
	case PaidMedia:
		invokeMarker(u.paidMediaUnion)
	case BackgroundFill:
		invokeMarker(u.backgroundFillUnion)
	case BackgroundType:
		invokeMarker(u.backgroundTypeUnion)
	case BotCommandScope:
		invokeMarker(u.botCommandScopeUnion)
	case InlineQueryResult:
		invokeMarker(u.inlineQueryResultUnion)
	case InputMedia:
		invokeMarker(u.inputMediaUnion)
	case OwnedGift:
		invokeMarker(u.ownedGiftUnion)
	case TransactionPartner:
		invokeMarker(u.transactionPartnerUnion)
	case MenuButton:
		invokeMarker(u.menuButtonUnion)
	case ChatBoostSource:
		invokeMarker(u.chatBoostSourceUnion)
	case InputStoryContent:
		invokeMarker(u.inputStoryContentUnion)
	case InputProfilePhoto:
		invokeMarker(u.inputProfilePhotoUnion)
	case InputPaidMedia:
		invokeMarker(u.inputPaidMediaUnion)
	case RevenueWithdrawalState:
		invokeMarker(u.revenueWithdrawalStateUnion)
	case StoryAreaType:
		invokeMarker(u.storyAreaTypeUnion)
	case RichText:
		invokeMarker(u.richTextUnion)
	case RichBlock:
		invokeMarker(u.richBlockUnion)
	case InputRichBlock:
		invokeMarker(u.inputRichBlockUnion)
	case WidgetQueryType:
		invokeMarker(u.widgetQueryTypeUnion)
	case ChatShareTheme:
		invokeMarker(u.chatShareThemeUnion)
	case EmojiType:
		invokeMarker(u.emojiTypeUnion)
	case InputMessageContent:
		invokeMarker(u.inputMessageContentUnion)
	case PassportElementError:
		invokeMarker(u.passportElementErrorUnion)
	case ReplyMarkup:
		invokeMarker(u.replyMarkupUnion)
	case MaybeInaccessibleMessage:
		invokeMarker(u.maybeInaccessibleMessageUnion)
	default:
		return false
	}

	return true
}
