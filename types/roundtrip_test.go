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

// unionSpec Задаёт конкретный вариант union-интерфейса: тип варианта,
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

// unionSamples Конкретные листовые варианты union-интерфейсов для филлера.
var unionSamples = map[reflect.Type]unionSpec{
	reflect.TypeOf((*types.ChatMember)(nil)).Elem():               {concrete: reflect.TypeOf(&types.ChatMemberOwner{}), discField: "status", discValue: "creator"},
	reflect.TypeOf((*types.ReactionType)(nil)).Elem():             {concrete: reflect.TypeOf(&types.ReactionTypeEmoji{}), discField: "type", discValue: "emoji"},
	reflect.TypeOf((*types.MessageOrigin)(nil)).Elem():            {concrete: reflect.TypeOf(&types.MessageOriginUser{}), discField: "type", discValue: "user"},
	reflect.TypeOf((*types.PaidMedia)(nil)).Elem():                {concrete: reflect.TypeOf(&types.PaidMediaPreview{}), discField: "type", discValue: "preview"},
	reflect.TypeOf((*types.BackgroundFill)(nil)).Elem():           {concrete: reflect.TypeOf(&types.BackgroundFillSolid{}), discField: "type", discValue: "solid"},
	reflect.TypeOf((*types.BackgroundType)(nil)).Elem():           {concrete: reflect.TypeOf(&types.BackgroundTypeFill{}), discField: "type", discValue: "fill", deep: reflect.TypeOf(&types.BackgroundTypeWallpaper{}), deepDiscField: "type", deepDiscValue: "wallpaper"},
	reflect.TypeOf((*types.BotCommandScope)(nil)).Elem():          {concrete: reflect.TypeOf(&types.BotCommandScopeDefault{}), discField: "type", discValue: "default"},
	reflect.TypeOf((*types.InlineQueryResult)(nil)).Elem():        {concrete: reflect.TypeOf(&types.InlineQueryResultArticle{}), discField: "type", discValue: "article", deep: reflect.TypeOf(&types.InlineQueryResultGame{}), deepDiscField: "type", deepDiscValue: "game"},
	reflect.TypeOf((*types.InputMedia)(nil)).Elem():               {concrete: reflect.TypeOf(&types.InputMediaPhoto{}), discField: "type", discValue: "photo"},
	reflect.TypeOf((*types.OwnedGift)(nil)).Elem():                {concrete: reflect.TypeOf(&types.OwnedGiftRegular{}), discField: "type", discValue: "regular"},
	reflect.TypeOf((*types.TransactionPartner)(nil)).Elem():       {concrete: reflect.TypeOf(&types.TransactionPartnerUser{}), discField: "type", discValue: "user"},
	reflect.TypeOf((*types.MenuButton)(nil)).Elem():               {concrete: reflect.TypeOf(&types.MenuButtonCommands{}), discField: "type", discValue: "commands"},
	reflect.TypeOf((*types.ChatBoostSource)(nil)).Elem():          {concrete: reflect.TypeOf(&types.ChatBoostSourcePremium{}), discField: "source", discValue: "premium"},
	reflect.TypeOf((*types.InputStoryContent)(nil)).Elem():        {concrete: reflect.TypeOf(&types.InputStoryContentPhoto{}), discField: "type", discValue: "photo"},
	reflect.TypeOf((*types.InputProfilePhoto)(nil)).Elem():        {concrete: reflect.TypeOf(&types.InputProfilePhotoStatic{}), discField: "type", discValue: "static"},
	reflect.TypeOf((*types.InputPaidMedia)(nil)).Elem():           {concrete: reflect.TypeOf(&types.InputPaidMediaPhoto{}), discField: "type", discValue: "photo"},
	reflect.TypeOf((*types.RevenueWithdrawalState)(nil)).Elem():   {concrete: reflect.TypeOf(&types.RevenueWithdrawalStatePending{}), discField: "type", discValue: "pending"},
	reflect.TypeOf((*types.StoryAreaType)(nil)).Elem():            {concrete: reflect.TypeOf(&types.StoryAreaTypeLocation{}), discField: "type", discValue: "location"},
	reflect.TypeOf((*types.RichText)(nil)).Elem():                 {concrete: reflect.TypeOf(&types.RichTextText{}), discField: "type", discValue: "text"},
	reflect.TypeOf((*types.RichBlock)(nil)).Elem():                {concrete: reflect.TypeOf(&types.RichBlockDivider{}), discField: "type", discValue: "divider"},
	reflect.TypeOf((*types.InputRichBlock)(nil)).Elem():           {concrete: reflect.TypeOf(&types.InputRichBlockDivider{}), discField: "type", discValue: "divider"},
	reflect.TypeOf((*types.WidgetQueryType)(nil)).Elem():          {concrete: reflect.TypeOf(&types.WidgetQueryTypeData{}), discField: "type", discValue: "data"},
	reflect.TypeOf((*types.ChatShareTheme)(nil)).Elem():           {concrete: reflect.TypeOf(&types.ChatShareThemeEmoji{}), discField: "type", discValue: "emoji"},
	reflect.TypeOf((*types.EmojiType)(nil)).Elem():                {concrete: reflect.TypeOf(&types.EmojiTypeEmoji{}), discField: "type", discValue: "emoji"},
	reflect.TypeOf((*types.InputMessageContent)(nil)).Elem():      {concrete: reflect.TypeOf(&types.InputTextMessageContent{})},
	reflect.TypeOf((*types.PassportElementError)(nil)).Elem():     {concrete: reflect.TypeOf(&types.PassportElementErrorUnspecified{})},
	reflect.TypeOf((*types.ReplyMarkup)(nil)).Elem():              {concrete: reflect.TypeOf(&types.InlineKeyboardMarkup{}), deep: reflect.TypeOf(&types.ReplyKeyboardRemove{})},
	reflect.TypeOf((*types.MaybeInaccessibleMessage)(nil)).Elem(): {concrete: reflect.TypeOf(types.Message{}), deep: reflect.TypeOf(types.InaccessibleMessage{})},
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

// fillValue Заполняет значение v тестовыми данными рекурсивно до глубины maxDepth.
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
	if v.Type() == reflect.TypeOf(types.Time{}) {
		v.Set(reflect.ValueOf(types.Time{Time: time.Unix(1700000000, 0).UTC()}))
		return
	}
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
				if field.Type == reflect.TypeOf(types.Time{}) {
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
