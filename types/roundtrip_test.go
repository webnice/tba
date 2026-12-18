package types_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/webnice/tba/v11/types"
)

// Задаёт конкретный вариант union-интерфейса: тип варианта,
// имя поля дискриминатора в JSON и его значение, а также листовой
// глубокий вариант для исчерпанной глубины интерфейсов.
type unionSpec struct {
	concrete      reflect.Type
	discField     string
	discValue     string
	deep          reflect.Type
	deepDiscField string
	deepDiscValue string
}

// Конкретные листовые варианты union-интерфейсов для филлера.
var unionSamples = map[reflect.Type]unionSpec{
	reflect.TypeFor[types.ChatMember]():               {concrete: reflect.TypeFor[*types.ChatMemberOwner](), discField: "status", discValue: "creator"},
	reflect.TypeFor[types.ReactionType]():             {concrete: reflect.TypeFor[*types.ReactionTypeEmoji](), discField: "type", discValue: "emoji"},
	reflect.TypeFor[types.MessageOrigin]():            {concrete: reflect.TypeFor[*types.MessageOriginUser](), discField: "type", discValue: "user"},
	reflect.TypeFor[types.PaidMedia]():                {concrete: reflect.TypeFor[*types.PaidMediaPreview](), discField: "type", discValue: "preview"},
	reflect.TypeFor[types.BackgroundFill]():           {concrete: reflect.TypeFor[*types.BackgroundFillSolid](), discField: "type", discValue: "solid"},
	reflect.TypeFor[types.BackgroundType]():           {concrete: reflect.TypeFor[*types.BackgroundTypeFill](), discField: "type", discValue: "fill", deep: reflect.TypeFor[*types.BackgroundTypeWallpaper](), deepDiscField: "type", deepDiscValue: "wallpaper"},
	reflect.TypeFor[types.BotCommandScope]():          {concrete: reflect.TypeFor[*types.BotCommandScopeDefault](), discField: "type", discValue: "default"},
	reflect.TypeFor[types.InlineQueryResult]():        {concrete: reflect.TypeFor[*types.InlineQueryResultArticle](), discField: "type", discValue: "article", deep: reflect.TypeFor[*types.InlineQueryResultGame](), deepDiscField: "type", deepDiscValue: "game"},
	reflect.TypeFor[types.InputMedia]():               {concrete: reflect.TypeFor[*types.InputMediaPhoto](), discField: "type", discValue: "photo"},
	reflect.TypeFor[types.OwnedGift]():                {concrete: reflect.TypeFor[*types.OwnedGiftRegular](), discField: "type", discValue: "regular"},
	reflect.TypeFor[types.TransactionPartner]():       {concrete: reflect.TypeFor[*types.TransactionPartnerUser](), discField: "type", discValue: "user"},
	reflect.TypeFor[types.MenuButton]():               {concrete: reflect.TypeFor[*types.MenuButtonCommands](), discField: "type", discValue: "commands"},
	reflect.TypeFor[types.ChatBoostSource]():          {concrete: reflect.TypeFor[*types.ChatBoostSourcePremium](), discField: "source", discValue: "premium"},
	reflect.TypeFor[types.InputStoryContent]():        {concrete: reflect.TypeFor[*types.InputStoryContentPhoto](), discField: "type", discValue: "photo"},
	reflect.TypeFor[types.InputProfilePhoto]():        {concrete: reflect.TypeFor[*types.InputProfilePhotoStatic](), discField: "type", discValue: "static"},
	reflect.TypeFor[types.InputPaidMedia]():           {concrete: reflect.TypeFor[*types.InputPaidMediaPhoto](), discField: "type", discValue: "photo"},
	reflect.TypeFor[types.RevenueWithdrawalState]():   {concrete: reflect.TypeFor[*types.RevenueWithdrawalStatePending](), discField: "type", discValue: "pending"},
	reflect.TypeFor[types.StoryAreaType]():            {concrete: reflect.TypeFor[*types.StoryAreaTypeLocation](), discField: "type", discValue: "location"},
	reflect.TypeFor[types.RichText]():                 {concrete: reflect.TypeFor[*types.RichTextText](), discField: "type", discValue: "text"},
	reflect.TypeFor[types.RichBlock]():                {concrete: reflect.TypeFor[*types.RichBlockDivider](), discField: "type", discValue: "divider"},
	reflect.TypeFor[types.InputRichBlock]():           {concrete: reflect.TypeFor[*types.InputRichBlockDivider](), discField: "type", discValue: "divider"},
	reflect.TypeFor[types.WidgetQueryType]():          {concrete: reflect.TypeFor[*types.WidgetQueryTypeData](), discField: "type", discValue: "data"},
	reflect.TypeFor[types.ChatShareTheme]():           {concrete: reflect.TypeFor[*types.ChatShareThemeEmoji](), discField: "type", discValue: "emoji"},
	reflect.TypeFor[types.EmojiType]():                {concrete: reflect.TypeFor[*types.EmojiTypeEmoji](), discField: "type", discValue: "emoji"},
	reflect.TypeFor[types.InputMessageContent]():      {concrete: reflect.TypeFor[*types.InputTextMessageContent]()},
	reflect.TypeFor[types.PassportElementError]():     {concrete: reflect.TypeFor[*types.PassportElementErrorUnspecified]()},
	reflect.TypeFor[types.ReplyMarkup]():              {concrete: reflect.TypeFor[*types.InlineKeyboardMarkup](), deep: reflect.TypeFor[*types.ReplyKeyboardRemove]()},
	reflect.TypeFor[types.MaybeInaccessibleMessage](): {concrete: reflect.TypeFor[types.Message](), deep: reflect.TypeFor[types.InaccessibleMessage]()},
}

// TestRoundTripAll Проверяет JSON round-trip для всех структур пакета.
func TestRoundTripAll(t *testing.T) {
	const (
		tplMarshal    = "тип %s: первая маршализация: %v"
		tplUnmarshal  = "тип %s: десериализация: %v"
		tplRemarshal  = "тип %s: вторая маршализация: %v"
		tplMismatch   = "тип %s: round-trip не совпал:\nпервая:  %s\nвторая:  %s"
		roundTripText = "тест"
		maxDepth      = 4
	)
	var (
		sampleType reflect.Type
		filled     reflect.Value
		first      []byte
		second     []byte
		restored   reflect.Value
		err        error
	)
	for _, sample := range allTypes {
		sampleType = reflect.TypeOf(sample)
		filled = reflect.New(sampleType).Elem()
		fillValue(filled, 0, maxDepth, 0)
		if first, err = json.Marshal(filled.Interface()); err != nil {
			t.Errorf(tplMarshal, sampleType, err)
			continue
		}
		restored = reflect.New(sampleType).Elem()
		if err = json.Unmarshal(first, restored.Addr().Interface()); err != nil {
			t.Errorf(tplUnmarshal, sampleType, err)
			continue
		}
		if second, err = json.Marshal(restored.Interface()); err != nil {
			t.Errorf(tplRemarshal, sampleType, err)
			continue
		}
		if !bytes.Equal(first, second) {
			t.Errorf(tplMismatch, sampleType, first, second)
		}
	}
}

// Заполняет значение v тестовыми данными рекурсивно до глубины maxDepth.
func fillValue(v reflect.Value, depth int, maxDepth int, ifaceDepth int) {
	const (
		roundTripText = "тест"
		roundTripNum  = 1
		maxIfaceDepth = 2
	)
	var (
		elem      reflect.Value
		i         int
		spec      unionSpec
		ok        bool
		concrete  reflect.Value
		target    reflect.Value
		field     reflect.StructField
		j         int
		variant   reflect.Type
		discField string
		discValue string
		deepMode  bool
	)
	if !v.CanSet() {
		return
	}
	if v.Type() == reflect.TypeFor[types.Time]() {
		v.Set(reflect.ValueOf(types.Time{Time: time.Unix(1700000000, 0).UTC()}))
		return
	}
	//goland:noinspection GoSwitchMissingCasesForIotaConsts
	switch v.Kind() {
	case reflect.Pointer:
		if depth >= maxDepth {
			return
		}
		elem = reflect.New(v.Type().Elem()).Elem()
		fillValue(elem, depth+1, maxDepth, ifaceDepth)
		v.Set(elem.Addr())
	case reflect.Struct:
		for i = 0; i < v.NumField(); i++ {
			fillValue(v.Field(i), depth+1, maxDepth, ifaceDepth)
		}
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
			v.SetBytes([]byte(roundTripText))
			return
		}
		if v.Len() == 0 {
			elem = reflect.New(v.Type().Elem()).Elem()
			fillValue(elem, depth+1, maxDepth, ifaceDepth)
			if v.Kind() == reflect.Slice {
				v.Set(reflect.Append(v, elem))
			}
		}
	case reflect.Map:
		if v.IsNil() {
			v.Set(reflect.MakeMap(v.Type()))
		}
		elem = reflect.New(v.Type().Elem()).Elem()
		fillValue(elem, depth+1, maxDepth, ifaceDepth)
		key := reflect.New(v.Type().Key()).Elem()
		fillValue(key, depth+1, maxDepth, ifaceDepth)
		v.SetMapIndex(key, elem)
	case reflect.String:
		v.SetString(roundTripText)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(roundTripNum)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(roundTripNum)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(roundTripNum)
	case reflect.Interface:
		if spec, ok = unionSamples[v.Type()]; !ok {
			return
		}
		variant = spec.concrete
		discField = spec.discField
		discValue = spec.discValue
		deepMode = ifaceDepth >= maxIfaceDepth && spec.deep != nil
		if deepMode {
			variant = spec.deep
			discField = spec.deepDiscField
			discValue = spec.deepDiscValue
		}
		if variant.Kind() == reflect.Pointer {
			concrete = reflect.New(variant.Elem())
		} else {
			concrete = reflect.New(variant)
		}
		target = concrete.Elem()
		if !deepMode {
			fillValue(target, depth+1, maxDepth, ifaceDepth+1)
		}
		if discField != "" {
			for j = 0; j < target.NumField(); j++ {
				field = target.Type().Field(j)
				if strings.Split(field.Tag.Get("json"), ",")[0] == discField && field.Type.Kind() == reflect.String {
					target.Field(j).SetString(discValue)
				}
			}
		}
		if deepMode {
			for j = 0; j < target.NumField(); j++ {
				field = target.Type().Field(j)
				if field.Type == reflect.TypeFor[types.Time]() {
					target.Field(j).Set(reflect.ValueOf(types.Time{Time: time.Unix(0, 0).UTC()}))
				}
			}
		}
		if variant.Kind() == reflect.Pointer {
			v.Set(concrete)
		} else {
			v.Set(target)
		}
	}
}

// FuzzUnmarshal Проверяет отсутствие паник при десериализации произвольных данных.
func FuzzUnmarshal(f *testing.F) {
	const (
		seedUpdate       = `{"update_id":1,"message":{"message_id":1,"date":1700000000,"chat":{"id":1,"type":"private"},"text":"тест"}}`
		seedChatMember   = `{"chat":{"id":1,"type":"private"},"from":{"id":1,"is_bot":false,"first_name":"тест"},"date":1700000000,"old_chat_member":{"status":"member","user":{"id":1,"is_bot":false,"first_name":"тест"}},"new_chat_member":{"status":"creator","user":{"id":1,"is_bot":false,"first_name":"тест"},"is_anonymous":false}}`
		seedMessage      = `{"message_id":1,"date":1700000000,"chat":{"id":1,"type":"private"},"reply_markup":{"inline_keyboard":[[{"text":"тест","callback_data":"тест"}]]}}`
		seedStarTransact = `{"id":"тест","amount":1,"date":1700000000,"source":{"type":"user","transaction_type":"invoice_payment","user":{"id":1,"is_bot":false,"first_name":"тест"}}}`
		seedChatFullInfo = `{"id":1,"type":"private","share_theme":{"type":"background_fill_solid","color":1},"available_reactions":[{"type":"emoji","emoji":"👍"}]}`
	)
	var (
		update         types.Update
		chatMember     types.ChatMemberUpdated
		message        types.Message
		starTransact   types.StarTransaction
		chatFullInfo   types.ChatFullInfo
		chatBackground types.ChatBackground
	)
	f.Add([]byte(seedUpdate))
	f.Add([]byte(seedChatMember))
	f.Add([]byte(seedMessage))
	f.Add([]byte(seedStarTransact))
	f.Add([]byte(seedChatFullInfo))
	f.Fuzz(func(t *testing.T, data []byte) {
		_ = json.Unmarshal(data, &update)
		_ = json.Unmarshal(data, &chatMember)
		_ = json.Unmarshal(data, &message)
		_ = json.Unmarshal(data, &starTransact)
		_ = json.Unmarshal(data, &chatFullInfo)
		_ = json.Unmarshal(data, &chatBackground)
	})
}

// TestReplyParametersOmitZeroChatID Сериализация ReplyParameters без нулевого chat_id.
func TestReplyParametersOmitZeroChatID(t *testing.T) {
	const tplWrongJSON = "JSON ReplyParameters: ожидался %s, получен %s."
	var (
		data []byte
		err  error
	)

	if data, err = json.Marshal(types.ReplyParameters{MessageID: 42}); err != nil {
		t.Fatalf(tplWrongJSON, "no error", err)
	}
	if string(data) != `{"message_id":42}` {
		t.Fatalf(tplWrongJSON, `{"message_id":42}`, string(data))
	}
	if data, err = json.Marshal(types.ReplyParameters{MessageID: 42, ChatID: types.ChatID{ID: 100}}); err != nil {
		t.Fatalf(tplWrongJSON, "no error", err)
	}
	if string(data) != `{"message_id":42,"chat_id":100}` {
		t.Fatalf(tplWrongJSON, `{"message_id":42,"chat_id":100}`, string(data))
	}
}
