package bot

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/webnice/tba/v11/types"
)

// Документ машиночитаемой схемы Bot API.
type methodsSchemaDoc struct {
	Methods []methodSpec `json:"methods"`
}

// Описание параметра метода в машиночитаемой схеме Bot API.
type methodParamSpec struct {
	Name     string `json:"name"`
	GoType   string `json:"goType"`
	Required bool   `json:"required"`
}

// Описание метода в машиночитаемой схеме Bot API.
type methodSpec struct {
	Name    string            `json:"name"`
	Section string            `json:"section"`
	Returns string            `json:"returns"`
	Params  []methodParamSpec `json:"params"`
}

// Вариант union-типа для формирования тестовых запросов и ответов.
type methodUnionVariant struct {
	concrete  reflect.Type
	discField string
	discValue string
}

// Конкретные варианты union-интерфейсов пакета types для тестовых вызовов.
var methodUnionVariants = map[reflect.Type]methodUnionVariant{
	reflect.TypeFor[types.ChatMember]():               {concrete: reflect.TypeFor[types.ChatMemberOwner](), discField: "status", discValue: "creator"},
	reflect.TypeFor[types.ReactionType]():             {concrete: reflect.TypeFor[types.ReactionTypeEmoji](), discField: "type", discValue: "emoji"},
	reflect.TypeFor[types.MessageOrigin]():            {concrete: reflect.TypeFor[types.MessageOriginUser](), discField: "type", discValue: "user"},
	reflect.TypeFor[types.PaidMedia]():                {concrete: reflect.TypeFor[types.PaidMediaPreview](), discField: "type", discValue: "preview"},
	reflect.TypeFor[types.BackgroundFill]():           {concrete: reflect.TypeFor[types.BackgroundFillSolid](), discField: "type", discValue: "solid"},
	reflect.TypeFor[types.BackgroundType]():           {concrete: reflect.TypeFor[types.BackgroundTypeFill](), discField: "type", discValue: "fill"},
	reflect.TypeFor[types.BotCommandScope]():          {concrete: reflect.TypeFor[types.BotCommandScopeDefault](), discField: "type", discValue: "default"},
	reflect.TypeFor[types.InlineQueryResult]():        {concrete: reflect.TypeFor[types.InlineQueryResultArticle](), discField: "type", discValue: "article"},
	reflect.TypeFor[types.InputMedia]():               {concrete: reflect.TypeFor[types.InputMediaPhoto](), discField: "type", discValue: "photo"},
	reflect.TypeFor[types.OwnedGift]():                {concrete: reflect.TypeFor[types.OwnedGiftRegular](), discField: "type", discValue: "regular"},
	reflect.TypeFor[types.TransactionPartner]():       {concrete: reflect.TypeFor[types.TransactionPartnerOther](), discField: "type", discValue: "other"},
	reflect.TypeFor[types.MenuButton]():               {concrete: reflect.TypeFor[types.MenuButtonCommands](), discField: "type", discValue: "commands"},
	reflect.TypeFor[types.ChatBoostSource]():          {concrete: reflect.TypeFor[types.ChatBoostSourcePremium](), discField: "source", discValue: "premium"},
	reflect.TypeFor[types.InputStoryContent]():        {concrete: reflect.TypeFor[types.InputStoryContentPhoto](), discField: "type", discValue: "photo"},
	reflect.TypeFor[types.InputProfilePhoto]():        {concrete: reflect.TypeFor[types.InputProfilePhotoStatic](), discField: "type", discValue: "static"},
	reflect.TypeFor[types.InputPaidMedia]():           {concrete: reflect.TypeFor[types.InputPaidMediaPhoto](), discField: "type", discValue: "photo"},
	reflect.TypeFor[types.RevenueWithdrawalState]():   {concrete: reflect.TypeFor[types.RevenueWithdrawalStatePending](), discField: "type", discValue: "pending"},
	reflect.TypeFor[types.StoryAreaType]():            {concrete: reflect.TypeFor[types.StoryAreaTypeLink](), discField: "type", discValue: "link"},
	reflect.TypeFor[types.RichText]():                 {concrete: reflect.TypeFor[types.RichTextText](), discField: "type", discValue: "text"},
	reflect.TypeFor[types.RichBlock]():                {concrete: reflect.TypeFor[types.RichBlockDivider](), discField: "type", discValue: "divider"},
	reflect.TypeFor[types.InputRichBlock]():           {concrete: reflect.TypeFor[types.InputRichBlockDivider](), discField: "type", discValue: "divider"},
	reflect.TypeFor[types.WidgetQueryType]():          {concrete: reflect.TypeFor[types.WidgetQueryTypeData](), discField: "type", discValue: "data"},
	reflect.TypeFor[types.ChatShareTheme]():           {concrete: reflect.TypeFor[types.ChatShareThemeEmoji](), discField: "type", discValue: "emoji"},
	reflect.TypeFor[types.EmojiType]():                {concrete: reflect.TypeFor[types.EmojiTypeEmoji](), discField: "type", discValue: "emoji"},
	reflect.TypeFor[types.InputMessageContent]():      {concrete: reflect.TypeFor[types.InputTextMessageContent]()},
	reflect.TypeFor[types.PassportElementError]():     {concrete: reflect.TypeFor[types.PassportElementErrorUnspecified]()},
	reflect.TypeFor[types.ReplyMarkup]():              {concrete: reflect.TypeFor[types.InlineKeyboardMarkup]()},
	reflect.TypeFor[types.MaybeInaccessibleMessage](): {concrete: reflect.TypeFor[types.InaccessibleMessage]()},
}

// TestAllAPIMethods Вызывает каждый метод Bot API из схемы против мок-сервера:
// успешный вызов с полным запросом, ошибки валидации по каждому обязательному
// полю и ошибки разбора union-результата.
func TestAllAPIMethods(t *testing.T) {
	const (
		tplFatalSchema = "Чтение схемы Bot API: %v."
		tplFatalParse  = "Разбор схемы Bot API: %v."
		tplUnknown     = "Метод %s не найден в схеме Bot API."
		tplNotCalled   = "Метод схемы %s не вызван тестом."
	)

	var (
		doc     methodsSchemaDoc
		specs   map[string]methodSpec
		called  map[string]bool
		apiType reflect.Type
		method  reflect.Method
		spec    methodSpec
		ok      bool
		name    string
	)

	if buf, err := os.ReadFile("../schema/bot-api.json"); err != nil {
		t.Fatalf(tplFatalSchema, err)
	} else if err = json.Unmarshal(buf, &doc); err != nil {
		t.Fatalf(tplFatalParse, err)
	}
	specs = make(map[string]methodSpec, len(doc.Methods))
	for _, spec = range doc.Methods {
		specs[spec.Name] = spec
	}
	called = make(map[string]bool, len(doc.Methods))
	apiType = reflect.TypeFor[*API]()
	for n := range apiType.NumMethod() {
		method = apiType.Method(n)
		// Служебные методы клиента (WithContext, Call, Download и др.) тестируются отдельно.
		if name, ok = schemaNameByGoName(method.Name); !ok {
			continue
		}
		if spec, ok = specs[name]; !ok {
			continue
		}
		called[name] = true
		t.Run(method.Name, func(t *testing.T) {
			runMethodCase(t, method, spec)
		})
	}
	// Каждый метод схемы должен быть вызван.
	for name = range specs {
		if !called[name] {
			t.Errorf(tplNotCalled, name)
		}
	}
}

// runMethodCase Прогоняет успешный вызов, ошибки валидации и ошибку разбора union-ответа одного метода.
func runMethodCase(t *testing.T, method reflect.Method, spec methodSpec) {
	t.Helper()

	const (
		tplFatalAnswer = "Формирование ответа метода %s: %v."
		tplFatalCall   = "%s() вернул ошибку: %v."
		tplWrongMethod = "Вызван метод %q, ожидался %q."
		tplWantValErr  = "%s() с невалидным запросом (поле %q) не вернул ошибку."
		tplHTTPOnVal   = "%s() выполнил HTTP-вызов при ошибке валидации."
		tplWantDecErr  = "%s() с некорректным union-ответом не вернул ошибку."
	)

	var (
		reqType   reflect.Type
		full      reflect.Value
		partial   reflect.Value
		validator requestValidator
		ok        bool
		args      []reflect.Value
		out       []reflect.Value
		result    jsonResult
		answer    string
		m         *mockServer
		api       *API
		before    int
		err       error
	)

	reqType, answer, result = methodAnswer(t, method, spec)
	m = newMockServer(answer)
	defer m.close()
	api = newMockClient(t, m)
	// Успешный вызов с заполненным запросом.
	args = []reflect.Value{reflect.ValueOf(api)}
	if reqType != nil {
		full = methodSampleValue(reqType, true, 0)
		// Методы редактирования принимают либо inline_message_id, либо пару chat_id + message_id.
		if fv := full.FieldByName("InlineMessageID"); fv.IsValid() {
			fv.Set(reflect.Zero(fv.Type()))
		}
		args = append(args, full)
	}
	out = method.Func.Call(args)
	if err = callError(out); err != nil {
		t.Fatalf(tplFatalCall, method.Name, err)
	}
	if got := m.getMethods(); len(got) != 1 || got[0] != spec.Name {
		t.Errorf(tplWrongMethod, got, spec.Name)
	}
	// Проверка ошибок валидации по каждому обязательному полю запроса.
	if reqType != nil {
		if validator, ok = reflect.New(reqType).Elem().Interface().(requestValidator); ok && validator.Validate() != nil {
			// Полностью пустой запрос отклоняется до HTTP-вызова.
			before = len(m.getMethods())
			args[1] = reflect.Zero(reqType)
			if err = callError(method.Func.Call(args)); err == nil {
				t.Errorf(tplWantValErr, method.Name, "<весь запрос>")
			}
			if len(m.getMethods()) != before {
				t.Errorf(tplHTTPOnVal, method.Name)
			}
		}
		for n := range reqType.NumField() {
			partial = reflect.New(reqType).Elem()
			partial.Set(full)
			partial.Field(n).Set(reflect.Zero(reqType.Field(n).Type))
			if validator, ok = partial.Interface().(requestValidator); !ok || validator.Validate() == nil {
				continue
			}
			args[1] = partial
			if err = callError(method.Func.Call(args)); err == nil {
				t.Errorf(tplWantValErr, method.Name, reqType.Field(n).Name)
			}
		}
	}
	// Ветки ошибки транспорта (doRequest) и разбора union-результата (catalog.Decode).
	if result.isUnion {
		for _, badAnswer := range []string{
			`{"ok":false,"error_code":400,"description":"bad request"}`,
			`{"ok":true,"result":{"unknown":"value"}}`,
			`{"ok":true,"result":[{"unknown":"value"}]}`,
		} {
			badSrv := newMockServer(badAnswer)
			badArgs := []reflect.Value{reflect.ValueOf(newMockClient(t, badSrv))}
			if reqType != nil {
				badArgs = append(badArgs, full)
			}
			if err = callError(method.Func.Call(badArgs)); err == nil {
				t.Errorf(tplWantDecErr, method.Name)
			}
			badSrv.close()
		}
	}
	// Цель редактирования через inline_message_id: успешный вызов и конфликт с chat_id/message_id.
	if reqType != nil {
		if inlineField := full.FieldByName("InlineMessageID"); inlineField.IsValid() {
			inlineOnly := reflect.New(reqType).Elem()
			inlineOnly.Set(full)
			inlineOnly.FieldByName("ChatID").Set(reflect.Zero(inlineOnly.FieldByName("ChatID").Type()))
			inlineOnly.FieldByName("MessageID").Set(reflect.Zero(inlineOnly.FieldByName("MessageID").Type()))
			inlineOnly.FieldByName("InlineMessageID").Set(reflect.ValueOf(ptrOf("inline-1")))
			inlineSrv := newMockServer(answer)
			args[1] = inlineOnly
			args[0] = reflect.ValueOf(newMockClient(t, inlineSrv))
			if err = callError(method.Func.Call(args)); err != nil {
				t.Errorf(tplFatalCall, method.Name+"(inline)", err)
			}
			inlineSrv.close()
			// Одновременное указание inline_message_id и пары chat_id + message_id отклоняется.
			conflict := reflect.New(reqType).Elem()
			conflict.Set(full)
			conflict.FieldByName("InlineMessageID").Set(reflect.ValueOf(ptrOf("inline-1")))
			args[1] = conflict
			if err = callError(method.Func.Call(args)); err == nil {
				t.Errorf(tplWantValErr, method.Name, "InlineMessageID+ChatID")
			}
		}
	}
}

// Описание формы результата метода для формирования ответа мока.
type jsonResult struct {
	isUnion bool
	isSlice bool
}

// methodAnswer Возвращает тип запроса (или nil) и тело ответа мока для метода.
func methodAnswer(t *testing.T, method reflect.Method, spec methodSpec) (reqType reflect.Type, answer string, result jsonResult) {
	t.Helper()

	const (
		tplFatalMarshal = "Маршализация результата %s: %v."
		resultTemplate  = `{"ok":true,"result":%s}`
		boolAnswer      = `{"ok":true,"result":true}`
	)

	var (
		rt  reflect.Type
		val reflect.Value
		raw []byte
		err error
	)

	if method.Type.NumIn() == 2 {
		reqType = method.Type.In(1)
	}
	if method.Type.NumOut() == 1 {
		return reqType, boolAnswer, result
	}
	rt = method.Type.Out(0)
	if rt.Kind() == reflect.Interface {
		result.isUnion = true
	} else if rt.Kind() == reflect.Slice && rt.Elem().Kind() == reflect.Interface {
		result.isUnion = true
		result.isSlice = true
	}
	val = methodSampleValue(rt, false, 0)
	if rt.Kind() == reflect.Slice {
		val = reflect.MakeSlice(rt, 1, 1)
		val.Index(0).Set(methodSampleValue(rt.Elem(), false, 1))
	}
	if raw, err = json.Marshal(val.Interface()); err != nil {
		t.Fatalf(tplFatalMarshal, spec.Name, err)
	}

	return reqType, fmt.Sprintf(resultTemplate, raw), result
}

// callError Извлекает ошибку из последнего возвращаемого значения метода.
func callError(out []reflect.Value) (ret error) {
	var (
		last reflect.Value
	)

	last = out[len(out)-1]
	if !last.IsNil() {
		ret = last.Interface().(error)
	}

	return
}

// schemaNameByGoName Возвращает имя метода Bot API по имени метода Go.
func schemaNameByGoName(goName string) (name string, ok bool) {
	var (
		r []rune
	)

	switch goName {
	case "WithContext", "Call", "Download", "DownloadTo", "GetFileDirectURL", "Updates", "WebhookHandler", "Version":
		return "", false
	}
	r = []rune(goName)
	r[0] = unicode.ToLower(r[0])

	return string(r), true
}

// methodSampleValue Строит заполненное тестовое значение типа rt.
// При upload=true файлы создаются с содержимым (multipart), иначе — как объекты ответа API.
func methodSampleValue(rt reflect.Type, upload bool, depth int) (ret reflect.Value) {
	const maxDepth = 5

	var (
		variant methodUnionVariant
		elem    reflect.Value
		key     reflect.Value
		ok      bool
		n       int
	)

	// Разрыв рекурсии по ссылочным видам; структуры и интерфейсы заполняются всегда,
	// так как цикл по значению в Go невозможен без Pointer, Slice или Map.
	if depth >= maxDepth {
		switch rt.Kind() {
		case reflect.Pointer, reflect.Map:
			return reflect.Zero(rt)
		case reflect.Slice:
			return reflect.MakeSlice(rt, 0, 0)
		}
	}
	if rt == reflect.TypeFor[types.Time]() {
		return reflect.ValueOf(types.Time{Time: time.Unix(1700000000, 0).UTC()})
	}
	if rt == reflect.TypeFor[time.Time]() {
		return reflect.ValueOf(time.Unix(1700000000, 0).UTC())
	}
	if rt == reflect.TypeFor[types.ChatID]() {
		return reflect.ValueOf(types.ChatID{ID: 100})
	}
	if rt == reflect.TypeFor[types.File]() {
		if upload {
			return reflect.ValueOf(types.FileFromBytes([]byte("file-data")))
		}
		return reflect.ValueOf(types.File{FileID: "file-id", FileUniqueID: "unique-id", FileSize: 10})
	}
	//goland:noinspection GoSwitchMissingCasesForIotaConsts
	switch rt.Kind() {
	case reflect.Pointer:
		elem = methodSampleValue(rt.Elem(), upload, depth+1)
		ret = reflect.New(rt.Elem())
		ret.Elem().Set(elem)
	case reflect.Interface:
		if variant, ok = methodUnionVariants[rt]; !ok {
			return reflect.Zero(rt)
		}
		if variant.concrete.Kind() == reflect.Pointer {
			ret = reflect.New(variant.concrete.Elem())
			fillStructFields(ret.Elem(), upload, depth+1)
		} else {
			ret = reflect.New(variant.concrete).Elem()
			fillStructFields(ret, upload, depth+1)
		}
		if variant.discField != "" {
			setDiscriminator(ret, variant.discField, variant.discValue)
		}
	case reflect.Struct:
		ret = reflect.New(rt).Elem()
		fillStructFields(ret, upload, depth+1)
	case reflect.Slice:
		// Медиагруппы и наборы стикеров верхнего уровня требуют не менее двух элементов.
		length := 1
		if upload && depth == 1 {
			length = 2
		}
		ret = reflect.MakeSlice(rt, length, length)
		for n = range length {
			ret.Index(n).Set(methodSampleValue(rt.Elem(), upload, depth+1))
		}
	case reflect.Array:
		ret = reflect.New(rt).Elem()
		for n = range rt.Len() {
			ret.Index(n).Set(methodSampleValue(rt.Elem(), upload, depth+1))
		}
	case reflect.Map:
		ret = reflect.MakeMap(rt)
		key = methodSampleValue(rt.Key(), upload, depth+1)
		elem = methodSampleValue(rt.Elem(), upload, depth+1)
		ret.SetMapIndex(key, elem)
	case reflect.String:
		ret = reflect.New(rt).Elem()
		ret.SetString("sample")
	case reflect.Bool:
		ret = reflect.New(rt).Elem()
		ret.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		ret = reflect.New(rt).Elem()
		ret.SetInt(1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		ret = reflect.New(rt).Elem()
		ret.SetUint(1)
	case reflect.Float32, reflect.Float64:
		ret = reflect.New(rt).Elem()
		ret.SetFloat(1.5)
	default:
		ret = reflect.Zero(rt)
	}

	return
}

// Заполнение экспортируемых полей структуры тестовыми значениями.
func fillStructFields(v reflect.Value, upload bool, depth int) {
	var (
		field reflect.StructField
		n     int
	)

	for n = range v.NumField() {
		field = v.Type().Field(n)
		if field.PkgPath != "" || field.Tag.Get("json") == "-" {
			continue
		}
		if !v.Field(n).CanSet() {
			continue
		}
		v.Field(n).Set(methodSampleValue(field.Type, upload, depth))
	}
}

// Установка строкового поля дискриминатора union-варианта по json-тегу.
func setDiscriminator(v reflect.Value, discField, discValue string) {
	var (
		field reflect.StructField
		n     int
	)

	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	for n = range v.NumField() {
		field = v.Type().Field(n)
		if strings.Split(field.Tag.Get("json"), ",")[0] == discField && field.Type.Kind() == reflect.String {
			v.Field(n).SetString(discValue)
			return
		}
	}
}

// TestCustomRequestValidation Проверяет граничные условия кастомных валидаторов запросов.
func TestCustomRequestValidation(t *testing.T) {
	const (
		tplFatalNew = "New() вернул ошибку: %v."
		tplFatalMsg = "SendMessage() вернул ошибку: %v."
		tplWantPoll = "SendPoll() с 13 опциями не вернул ошибку валидации."
		tplWantEdit = "EditMessageText() без цели не вернул ошибку валидации."
	)

	var (
		m    *mockServer
		api  *API
		cid  = types.ChatID{ID: 100}
		opts []types.InputPollOption
		err  error
	)

	m = newMockServer(`{"ok":true,"result":{"message_id":1,"date":1700000000,"chat":{"id":100,"type":"private"}}}`)
	defer m.close()
	if api, err = New("TOKEN", WithEndpoint(m.endpoint(), m.endpoint())); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	// Текст без указания цели (ни inline_message_id, ни chat_id).
	if _, err = api.EditMessageText(EditMessageTextRequest{Text: "x"}); err == nil {
		t.Error(tplWantEdit)
	}
	// Превышение максимального числа вариантов ответа в SendPoll.
	opts = make([]types.InputPollOption, 13)
	for n := range opts {
		opts[n] = types.InputPollOption{Text: "opt"}
	}
	if _, err = api.SendPoll(SendPollRequest{ChatID: cid, Question: "q", Options: opts}); err == nil {
		t.Error(tplWantPoll)
	}
}
