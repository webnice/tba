// Конструктор методов bot: генерирует request-структуры и методы API из
// машиночитаемой схемы Bot API. Методы с файлами и нестандартной логикой
// пишутся вручную и перечислены в списке skip.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

// Документ машиночитаемой схемы Bot API.
type schema struct {
	Methods []method `json:"methods"`
}

// Описание одного метода Bot API.
type method struct {
	Name    string  `json:"name"`
	Section string  `json:"section"`
	Returns string  `json:"returns"`
	Params  []field `json:"params"`
}

// Описание одного параметра метода.
type field struct {
	Name     string `json:"name"`
	GoType   string `json:"goType"`
	Required bool   `json:"required"`
}

// Имена выходных файлов по секциям схемы.
var sectionFiles = map[string]string{
	"Available methods": "methods_available",
	"Updating messages": "methods_updating",
	"Stickers":          "methods_stickers",
	"Payments":          "methods_payments",
	"Telegram Passport": "methods_passport",
	"Games":             "methods_games",
	"Inline mode":       "methods_inline",
	"Getting updates":   "methods_updates_gen",
	"Details heading":   "methods_misc",
}

// Методы, исключаемые из генерации: пишутся вручную.
var skipMethods = map[string]bool{
	"createNewStickerSet":               true, // InputSticker с файлами
	"addStickerToSet":                   true, // InputSticker с файлами
	"replaceStickerInSet":               true, // InputSticker с файлами
	"setChatPhoto":                      true, // файл
	"setStickerSetThumbnail":            true, // файл
	"setCustomEmojiStickerSetThumbnail": true, // файл
	"setMyProfilePhoto":                 true, // InputProfilePhoto
	"setBusinessAccountProfilePhoto":    true, // файл
}

// Методы с осмысленным булевым результатом: значение результата передаётся
// вызывающему (доступность имени и подобное), а не только успех вызова.
var boolResultMethods = map[string]bool{
	"checkBusinessAccountUsername": true,
}

// Заголовок сгенерированных файлов.
const generatedHeader = "// Код сгенерирован tools/methodsgen из schema/bot-api.json. НЕ РЕДАКТИРОВАТЬ ВРУЧНУЮ.\n\npackage bot\n\n"

// Точка входа генератора.
func main() {
	var (
		buf     []byte
		doc     *schema
		err     error
		exist   map[string]bool
		groups  map[string][]method
		section string
		methods []method
		m       method
		body    bytes.Buffer
		report  []string
	)

	if buf, err = os.ReadFile("schema/bot-api.json"); err != nil {
		fatal("чтение схемы: %v", err)
	}
	doc = new(schema)
	if err = json.Unmarshal(buf, doc); err != nil {
		fatal("разбор схемы: %v", err)
	}
	if exist, err = existingMethods(); err != nil {
		fatal("поиск существующих методов: %v", err)
	}
	groups = make(map[string][]method)
	for _, m = range doc.Methods {
		if skipMethods[m.Name] {
			continue
		}
		if exist[m.Name] {
			continue
		}
		section = m.Section
		if _, ok := sectionFiles[section]; !ok {
			fatal("неизвестная секция %q метода %s", section, m.Name)
		}
		groups[section] = append(groups[section], m)
	}
	for section, methods = range groups {
		body.Reset()
		body.WriteString(generatedHeader)
		body.WriteString(importsBlock(methods))
		sort.Slice(methods, func(i, j int) bool { return methods[i].Name < methods[j].Name })
		for _, m = range methods {
			body.WriteString(generateMethod(m))
			body.WriteString("\n")
		}
		if err = os.WriteFile("bot/"+sectionFiles[section]+".go", formatSource(body.Bytes()), 0644); err != nil {
			fatal("запись файла: %v", err)
		}
		report = append(report, fmt.Sprintf("%s: %d методов", sectionFiles[section], len(methods)))
	}
	fmt.Printf("сгенерировано: %s\n", strings.Join(report, "; "))
}

// Блок импортов сгенерированного файла.
func importsBlock(methods []method) (ret string) {
	var (
		useFmt  bool
		useJSON bool
		m       method
		f       field
	)

	for _, m = range methods {
		if _, ok := unionResultHelpers[m.Returns]; ok {
			useJSON = true
		}
		if _, ok := unionSliceResultHelper(m.Returns); ok {
			useJSON = true
		}
		for _, f = range m.Params {
			if f.Required && f.GoType == "string" {
				useFmt = true
			}
		}
	}
	switch {
	case useFmt && useJSON:
		return "import (\n\t\"encoding/json\"\n\t\"fmt\"\n\n\t\"github.com/webnice/tba/v11/types\"\n)\n\n"
	case useFmt:
		return "import (\n\t\"fmt\"\n\n\t\"github.com/webnice/tba/v11/types\"\n)\n\n"
	case useJSON:
		return "import (\n\t\"encoding/json\"\n\n\t\"github.com/webnice/tba/v11/types\"\n)\n\n"
	}

	return "import \"github.com/webnice/tba/v11/types\"\n\n"
}

// Имена уже реализованных методов пакета bot.
func existingMethods() (map[string]bool, error) {
	var (
		out []byte
		err error
		re  = regexp.MustCompile(`const methodName = "([a-zA-Z]+)"`)
		ret = make(map[string]bool)
	)

	if out, err = exec.Command("grep", "-rh", `const methodName`, "bot/").Output(); err != nil {
		return nil, err
	}
	for _, match := range re.FindAllStringSubmatch(string(out), -1) {
		ret[match[1]] = true
	}

	return ret, nil
}

// Генерация request-структуры и метода API.
func generateMethod(m method) (ret string) {
	var (
		b      strings.Builder
		retSig string
	)

	b.WriteString(structComment(m))
	b.WriteString("type " + requestName(m.Name) + " struct {\n")
	for _, f := range m.Params {
		b.WriteString(fieldLine(f))
	}
	b.WriteString("}\n\n")
	if v := validateBlock(m); v != "" {
		b.WriteString(v)
	}
	// Сигнатура метода по возвращаемому типу.
	retSig = resultSignature(m)
	b.WriteString(fmt.Sprintf("// %s %s\n", exportedName(m.Name), docFirstLine(m)))
	b.WriteString(fmt.Sprintf("func (api *API) %s(req %s) %s {\n", exportedName(m.Name), requestName(m.Name), retSig))
	b.WriteString(fmt.Sprintf("\tconst methodName = %q\n\n", m.Name))
	if m.Returns == "bool" || m.Returns == "" {
		if boolResultMethods[m.Name] {
			// Осмысленный булев результат: значение передаётся вызывающему.
			b.WriteString("\terr = api.doRequest(api.ctx, methodName, req, &ret)\n\n\treturn\n}\n")
		} else {
			b.WriteString("\terr = api.doRequest(api.ctx, methodName, req, nil)\n\n\treturn\n}\n")
		}
	} else if helper, ok := unionResultHelpers[m.Returns]; ok {
		// Результат-union: двухфазный разбор сырого ответа.
		b.WriteString("\tvar raw json.RawMessage\n\n")
		b.WriteString("\t// Получение сырого ответа: результат — union-объект.\n")
		b.WriteString("\tif err = api.doRequest(api.ctx, methodName, req, &raw); err != nil {\n\t\treturn\n\t}\n")
		b.WriteString("\t// Разбор union-объекта по дискриминатору.\n")
		b.WriteString(fmt.Sprintf("\tif ret, err = types.%s(raw); err != nil {\n", helper))
		b.WriteString("\t\terr = catalog.Decode.Bind(methodName, err.Error())\n\t}\n\n\treturn\n}\n")
	} else if helper, ok := unionSliceResultHelper(m.Returns); ok {
		// Результат — список union-объектов: двухфазный разбор элементов.
		b.WriteString("\tvar raw []json.RawMessage\n\n")
		b.WriteString("\t// Получение сырого ответа: результат — список union-объектов.\n")
		b.WriteString("\tif err = api.doRequest(api.ctx, methodName, req, &raw); err != nil {\n\t\treturn\n\t}\n")
		b.WriteString("\tret = make([]" + unionSliceElemType(m.Returns) + ", 0, len(raw))\n")
		b.WriteString("\tfor _, item := range raw {\n")
		b.WriteString("\t\tvar elem " + unionSliceElemType(m.Returns) + "\n")
		b.WriteString(fmt.Sprintf("\t\tif elem, err = types.%s(item); err != nil {\n", helper))
		b.WriteString("\t\t\terr = catalog.Decode.Bind(methodName, err.Error())\n\t\t\treturn\n\t\t}\n")
		b.WriteString("\t\tret = append(ret, elem)\n\t}\n\n\treturn\n}\n")
	} else {
		b.WriteString("\terr = api.doRequest(api.ctx, methodName, req, &ret)\n\n\treturn\n}\n")
	}

	return b.String()
}

// Результаты-union методов Bot API: имя экспортированного разборщика
// пакета types для двухфазной десериализации.
var unionResultHelpers = map[string]string{
	"ChatMember": "UnmarshalChatMember",
	"MenuButton": "UnmarshalMenuButton",
}

// Имя разборщика элемента для результата-списка union-объектов: имя
// разборщика и признак его наличия.
func unionSliceResultHelper(returns string) (ret string, ok bool) {
	var elem string

	if !strings.HasPrefix(returns, "[]") {
		return
	}
	elem = strings.TrimPrefix(returns, "[]")
	ret, ok = unionResultHelpers[elem]

	return
}

// Тип элемента результата-списка union-объектов с квалификацией пакета.
func unionSliceElemType(returns string) (ret string) {
	ret = "types." + strings.TrimPrefix(returns, "[]")

	return
}

// Имя request-структуры метода.
func requestName(methodName string) string {
	return exportedName(methodName) + "Request"
}

// Имя метода в Go.
func exportedName(name string) string {
	var (
		parts = strings.Split(name, "_")
		ret   strings.Builder
		p     string
	)

	for _, p = range parts {
		ret.WriteString(camelWord(p))
	}

	return ret.String()
}

// Слово в CamelCase с нормализацией аббревиатур.
func camelWord(word string) (ret string) {
	var (
		specials = map[string]string{
			"id": "ID", "ids": "IDs", "url": "URL", "uri": "URI",
			"html": "HTML", "nft": "NFT", "rtl": "RTL", "fs": "FS",
		}
		ok bool
	)

	if ret, ok = specials[word]; ok {
		return
	}
	if word == "" {
		return
	}

	return strings.ToUpper(word[:1]) + word[1:]
}

// Объявление поля request-структуры.
func fieldLine(f field) (ret string) {
	var (
		goType = normalizeType(f.GoType, f.Name)
		name   = fieldName(f.Name)
		tag    = f.Name
		opt    = !f.Required
	)

	if opt {
		if !strings.HasPrefix(goType, "[]") && !interfaceTypes[goType] {
			goType = "*" + goType
		}
		// Необязательные поля, включая слайсы, опускаются при пустом
		// значении: без omitempty слайс сериализуется как "null" и
		// отклоняется сервером Bot API.
		tag += ",omitempty"
	}

	return fmt.Sprintf("\t// Поле %s.\n\t%s %s `json:\"%s\"`\n", f.Name, name, goType, tag)
}

// Интерфейсные типы пакета types: nil-значение допустимо,
// указатели не ставятся.
var interfaceTypes = map[string]bool{
	"types.ReplyMarkup":          true,
	"types.InlineQueryResult":    true,
	"types.InputMedia":           true,
	"types.InputPaidMedia":       true,
	"types.InputStoryContent":    true,
	"types.InputProfilePhoto":    true,
	"types.InputSticker":         true,
	"types.InputChecklist":       true,
	"types.InputRichMessage":     true,
	"types.InputPollMedia":       true,
	"types.BotCommandScope":      true,
	"types.MenuButton":           true,
	"types.ReactionType":         true,
	"types.PassportElementError": true,
}

// Тип Go параметра по типу схемы.
func normalizeType(goType string, fieldName string) (ret string) {
	var (
		parts []string
	)

	switch {
	case goType == "File or string" || goType == "File":
		ret = "types.File"
		return
	case goType == "time.Time":
		ret = "types.Time"
		return
	case strings.HasSuffix(goType, " or string") && strings.Contains(fieldName, "chat_id"):
		ret = "types.ChatID"
		return
	case strings.Contains(goType, " or "):
		// Полиморфные объекты: единые интерфейсы пакета types.
		switch {
		case strings.Contains(goType, "ReplyKeyboardMarkup"):
			ret = "types.ReplyMarkup"
		case strings.Contains(goType, "InputPaidMedia"):
			ret = "[]types.InputPaidMedia"
		case strings.Contains(goType, "InputMedia"):
			ret = "[]types.InputMedia"
		default:
			parts = strings.Split(goType, " or ")
			ret = normalizeSingle(parts[0])
		}
		return
	case strings.HasPrefix(goType, "[]"):
		ret = "[]" + normalizeSingle(strings.TrimPrefix(goType, "[]"))
		return
	default:
		ret = normalizeSingle(goType)
	}

	return
}

// Тип одного (не составного) типа схемы.
func normalizeSingle(t string) (ret string) {
	switch t {
	case "string", "int64", "int32", "bool", "float64", "any":
		ret = t
		return
	}
	if strings.HasPrefix(t, "types.") {
		ret = t
		return
	}

	return "types." + t
}

// Имя поля структуры из имени параметра API.
func fieldName(name string) (ret string) {
	var (
		parts = strings.Split(name, "_")
		b     strings.Builder
	)

	for _, p := range parts {
		b.WriteString(camelWord(p))
	}
	ret = b.String()

	return
}

// Скалярный тип схемы.
func isScalar(t string) bool {
	switch t {
	case "string", "int64", "int32", "bool", "float64":
		return true
	}

	return false
}

// Встроенный тип Go.
func isBuiltin(t string) bool {
	return isScalar(t) || t == "any"
}

// Сигнатура результата метода по методу схемы.
func resultSignature(m method) (ret string) {
	if boolResultMethods[m.Name] {
		ret = "(ret bool, err error)"
		return
	}
	switch m.Returns {
	case "", "bool":
		ret = "(err error)"
	case "string":
		ret = "(ret string, err error)"
	case "int64":
		ret = "(ret int64, err error)"
	case "MessageId":
		ret = "(ret types.MessageID, err error)"
	default:
		if strings.HasPrefix(m.Returns, "[]") {
			ret = fmt.Sprintf("(ret []%s, err error)", qualifyType(strings.TrimPrefix(m.Returns, "[]")))
			return
		}
		ret = fmt.Sprintf("(ret %s, err error)", qualifyType(m.Returns))
	}

	return
}

// Импортированное имя типа результата.
func qualifyType(name string) (ret string) {
	if isScalar(name) || isBuiltin(name) {
		return name
	}

	return "types." + name
}

// Генерация валидации обязательных строковых параметров.
func validateBlock(m method) (ret string) {
	var (
		checks []string
		f      field
	)

	for _, f = range m.Params {
		if f.Required && f.GoType == "string" {
			checks = append(checks, f.Name)
		}
	}
	if len(checks) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("// Validate Проверка обязательных полей запроса %s.\n", requestName(m.Name)))
	b.WriteString(fmt.Sprintf("func (r %s) Validate() (err error) {\n", requestName(m.Name)))
	b.WriteString("\tconst errRequiredField = \"параметр %s не может быть пустым\"\n\n")
	for _, jsonName := range checks {
		b.WriteString(fmt.Sprintf("\tif r.%s == \"\" {\n\t\terr = fmt.Errorf(errRequiredField, %q)\n\t\treturn\n\t}\n", fieldName(jsonName), jsonName))
	}
	b.WriteString("\treturn\n}\n\n")

	return b.String()
}

// Комментарий request-структуры.
func structComment(m method) (ret string) {
	return fmt.Sprintf("// %s Параметры вызова %s.\n", requestName(m.Name), exportedName(m.Name))
}

// Краткое описание метода.
func docFirstLine(m method) (ret string) {
	ret = "Вызов метода Bot API " + m.Name + "."

	return
}

// Форматирование сгенерированного кода.
func formatSource(src []byte) (ret []byte) {
	var (
		out []byte
		err error
	)

	if out, err = format.Source(src); err != nil {
		fatal("форматирование: %v\n%s", err, src)
	}
	ret = out

	return
}

// Завершение с ошибкой.
func fatal(format string, args ...any) {
	_, _ = fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
