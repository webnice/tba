/*

Package typescheck — проверка полноты покрытия Bot API пакетом types.

Тест читает схему schema/bot-api.json и сверяет её с исходным кодом
пакета types через go/parser и go/types: каждый тип схемы должен быть
объявлен, каждое поле — присутствовать с корректным JSON-тегом, типом
и обязательностью. Пакет расположен отдельно от types, чтобы проверка
работала даже пока пакет types не компилируется.

*/

package typescheck

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Путь к машиночитаемой схеме Bot API относительно пакета теста.
const schemaTypesFile = "../../schema/bot-api.json"

// Директория проверяемого пакета types относительно пакета теста.
const typesDir = "../../types"

// Шаблон ошибки чтения схемы.
const tplSchemaRead = "не удалось прочитать схему %q: %v."

// Шаблон ошибки разбора схемы.
const tplSchemaParse = "не удалось разобрать схему %q: %v."

// Шаблон ошибки разбора файла пакета.
const tplParseFile = "не удалось разобрать файл %q: %v."

// Шаблон ошибки проверки.
const tplCheck = "пакет types: %s."

// Поле типа или параметр метода в схеме Bot API.
type schemaField struct {
	Name        string `json:"name"`
	APIType     string `json:"apiType"`
	GoType      string `json:"goType"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

// Тип объекта Bot API в схеме.
type schemaType struct {
	Name        string        `json:"name"`
	Section     string        `json:"section"`
	Description string        `json:"description"`
	Fields      []schemaField `json:"fields"`
}

// Корневая структура схемы Bot API.
type schema struct {
	Version string       `json:"version"`
	Types   []schemaType `json:"types"`
}

// Приведение имени сущности или поля Bot API к имени Go:
// snake_case → CamelCase с исправлением аббревиатур (Id → ID, Url → URL,
// Uri → URI), например message_id → MessageID, inline_url → InlineURL.
// Имена типов в схеме записаны в CamelCase (MessageId, LoginUrl) — они
// предварительно разбиваются на слова по границам прописных букв.
func normalizeName(name string) (ret string) {
	var (
		parts []string
		words []string
		part  string
		word  string
		lower string
		n     int
		i     int
	)

	parts = strings.Split(name, "_")
	for n = range parts {
		part = parts[n]
		if part == "" {
			continue
		}

		words = words[:0]
		start := 0

		for i = 1; i < len(part); i++ {
			if part[i] >= 'A' && part[i] <= 'Z' {
				words = append(words, part[start:i])
				start = i
			}
		}

		words = append(words, part[start:])

		for _, word = range words {
			lower = strings.ToLower(word)
			switch lower {
			case "id":
				word = "ID"
			case "ids":
				word = "IDs"
			case "url":
				word = "URL"
			case "uri":
				word = "URI"
			case "ip":
				word = "IP"
			case "api":
				word = "API"
			case "html":
				word = "HTML"
			case "rtl":
				word = "RTL"
			case "nft":
				word = "NFT"
			default:
				word = strings.ToUpper(word[:1]) + word[1:]
			}
			ret += word
		}
	}

	return
}

// Ожидаемое строковое представление типа поля по данным схемы.
func fieldTypeName(field schemaField) (ret string, ok bool) {
	var (
		goType string
	)

	goType = field.GoType
	switch goType {
	case "string", "int64", "int32", "bool", "float64", "File":
		ret, ok = goType, true
		return
	case "time.Time":
		ret, ok = "Time", true
		return
	case "int64 or string":
		// Union-поле идентификатора чата в объектах Bot API.
		ret, ok = "ChatID", true
		return
	}
	if strings.Contains(field.APIType, "InputMedia") && strings.Contains(field.APIType, " or ") {
		ret, ok = "InputMedia", true
		return
	}
	if strings.HasPrefix(goType, "[]") {
		var elem string
		rest, _ := strings.CutPrefix(goType, "[]")
		if elem, ok = fieldTypeName(schemaField{GoType: rest, APIType: field.APIType}); ok {
			ret, ok = "[]"+elem, true
		}
		return
	}

	return
}

// Поля отправки файлов: схема Bot API описывает их строкой
// (идентификатор, URL или attach://имя), пакет использует File для
// загрузки содержимого multipart-запроса.
var fileUploadExceptions = map[string]map[string]bool{
	"InputProfilePhotoStatic":   {"Photo": true},
	"InputProfilePhotoAnimated": {"Animation": true},
	"InputStoryContentPhoto":    {"Photo": true},
	"InputStoryContentVideo":    {"Video": true},
}

// Загрузка машиночитаемой схемы Bot API.
func loadSchema(t *testing.T) (ret *schema) {
	t.Helper()

	var (
		buf []byte
		err error
	)

	if buf, err = os.ReadFile(schemaTypesFile); err != nil {
		t.Fatalf(tplSchemaRead, schemaTypesFile, err)
	}
	ret = new(schema)
	if err = json.Unmarshal(buf, ret); err != nil {
		t.Fatalf(tplSchemaParse, schemaTypesFile, err)
	}

	return
}

// Загрузка объявленных типов пакета types через go/types.
func loadPackageTypes(t *testing.T) (ret map[string]types.Object) {
	t.Helper()

	const (
		packageName = "types"
	)

	var (
		fset    = token.NewFileSet()
		entries []os.DirEntry
		fh      *os.File
		file    *ast.File
		pkg     *types.Package
		conf    types.Config
		dir     string
		path    string
		name    string
		files   []*ast.File
		err     error
	)

	if dir, err = filepath.Abs(typesDir); err != nil {
		t.Fatalf(tplCheck, err)
	}
	if entries, err = os.ReadDir(dir); err != nil {
		t.Fatalf(tplCheck, err)
	}
	conf.Importer = importer.Default()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path = filepath.Join(dir, entry.Name())
		if fh, err = os.Open(path); err != nil {
			t.Fatalf(tplParseFile, path, err)
		}
		if file, err = parser.ParseFile(fset, path, fh, parser.AllErrors); err != nil {
			_ = fh.Close()
			t.Fatalf(tplParseFile, path, err)
		}
		_ = fh.Close()
		files = append(files, file)
	}
	if pkg, err = conf.Check(packageName, fset, files, nil); err != nil {
		t.Fatalf(tplCheck, err)
	}
	ret = make(map[string]types.Object)
	for _, name = range pkg.Scope().Names() {
		ret[name] = pkg.Scope().Lookup(name)
	}

	return
}

// Имена union-интерфейсов пакета types (union.go).
var unionInterfaces = map[string]bool{
	"ChatMember": true, "ReactionType": true, "MessageOrigin": true,
	"PaidMedia": true, "BackgroundFill": true, "BackgroundType": true,
	"BotCommandScope": true, "InlineQueryResult": true, "InputMedia": true,
	"InputMessageContent": true, "OwnedGift": true, "TransactionPartner": true,
	"MenuButton": true, "ChatBoostSource": true, "InputStoryContent": true,
	"InputProfilePhoto": true, "InputPaidMedia": true,
	"RevenueWithdrawalState": true, "StoryAreaType": true, "RichText": true,
	"RichBlock": true, "InputRichBlock": true, "WidgetQueryType": true,
	"ChatShareTheme": true, "EmojiType": true, "PassportElementError": true,
	"ReplyMarkup": true, "MaybeInaccessibleMessage": true,
}

// Проверка наличия метода UnmarshalJSON у типа.
func hasUnionUnmarshal(tname *types.TypeName) (ret bool) {
	var (
		ms = types.NewMethodSet(types.NewPointer(tname.Type()))
		n  int
	)

	for n = 0; n < ms.Len(); n++ {
		if ms.At(n).Obj().Name() == "UnmarshalJSON" {
			ret = true
			return
		}
	}

	return
}

// Проверка, является ли тип поля union-интерфейсом.
func unionFieldNeed(ft types.Type) (ret bool) {
	var (
		named *types.Named
		ok    bool
	)

	if slice, isSlice := ft.(*types.Slice); isSlice {
		ft = slice.Elem()
	}
	if ptr, isPtr := ft.(*types.Pointer); isPtr {
		ft = ptr.Elem()
	}
	if named, ok = ft.(*types.Named); ok {
		ret = unionInterfaces[named.Obj().Name()]
	}

	return
}

// Сверка одного типа схемы с объявленным типом пакета.
func checkType(t *testing.T, objects map[string]types.Object, st schemaType) {
	t.Helper()

	const tplNoType = "отсутствует тип %s."
	const tplNotStruct = "тип %s должен быть структурой."
	const tplNoField = "тип %s: отсутствует поле %s."
	const tplTag = "тип %s, поле %s: JSON-тег должен быть %q, получен %q."
	const tplType = "тип %s, поле %s: тип должен быть %s, получен %s."
	const tplNoUnmarshal = "тип %s: поле union-типа требует метода UnmarshalJSON."

	var (
		obj     types.Object
		tname   *types.TypeName
		strct   *types.Struct
		found   bool
		goName  string
		expType string
		ok      bool
		needUnm bool
		n, m    int
		tag     string
	)

	goName = normalizeName(st.Name)
	if obj, found = objects[goName]; !found {
		t.Errorf(tplNoType, goName)
		return
	}
	if len(st.Fields) == 0 {
		// Тип без полей: union-интерфейс или пустой маркерный объект.
		return
	}
	if goName == "File" {
		// Пакетный File — исходящий файл для отправки без JSON-полей
		// объекта ответа API (file_id, file_path и т. п.).
		return
	}
	tname, ok = obj.(*types.TypeName)
	if !ok {
		t.Errorf(tplNotStruct, goName)
		return
	}
	strct, ok = tname.Type().Underlying().(*types.Struct)
	if !ok {
		t.Errorf(tplNotStruct, goName)
		return
	}
	for n = range st.Fields {
		goField := normalizeName(st.Fields[n].Name)
		for m = 0; m < strct.NumFields(); m++ {
			if strct.Field(m).Name() != goField {
				continue
			}
			if unionFieldNeed(strct.Field(m).Type()) {
				needUnm = true
			}
			// Проверка JSON-тега и обязательности.
			tag = strct.Tag(m)
			if !strings.Contains(tag, fmt.Sprintf(`json:"%s`, st.Fields[n].Name)) {
				t.Errorf(tplTag, goName, goField, st.Fields[n].Name, tag)
			}
			if st.Fields[n].Required && (strings.Contains(tag, ",omitempty") || strings.Contains(tag, ",omitzero")) {
				t.Errorf(tplTag, goName, goField, st.Fields[n].Name+" (без omitempty/omitzero)", tag)
			}
			if !st.Fields[n].Required && !strings.Contains(tag, ",omitempty") && !strings.Contains(tag, ",omitzero") {
				t.Errorf(tplTag, goName, goField, st.Fields[n].Name+",omitempty или ,omitzero", tag)
			}
			// Проверка типа поля.
			if fileUploadExceptions[goName][goField] {
				// Поле отправки файла: допускается только пакетный File.
				got := types.TypeString(strct.Field(m).Type(), func(p *types.Package) string { return "" })
				if got != "File" {
					t.Errorf(tplType, goName, goField, "File", got)
				}
			} else if expType, ok = fieldTypeName(st.Fields[n]); ok {
				got := types.TypeString(strct.Field(m).Type(), func(p *types.Package) string { return "" })
				if got != expType {
					t.Errorf(tplType, goName, goField, expType, got)
				}
			}
			break
		}
		if m == strct.NumFields() {
			t.Errorf(tplNoField, goName, goField)
		}
	}
	if needUnm && !hasUnionUnmarshal(tname) {
		t.Errorf(tplNoUnmarshal, goName)
	}
}

// TestCompleteness Проверка полноты покрытия схемы Bot API пакетом types.
func TestCompleteness(t *testing.T) {
	var (
		sch     *schema
		objects map[string]types.Object
		n       int
	)

	sch = loadSchema(t)
	objects = loadPackageTypes(t)
	for n = range sch.Types {
		checkType(t, objects, sch.Types[n])
	}
}
