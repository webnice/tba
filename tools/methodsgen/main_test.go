package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestPureHelpers Проверяет вспомогательные функции генерации имён, типов и сигнатур.
func TestPureHelpers(t *testing.T) {
	const (
		tplWrong = "%s: ожидалось %q, получено %q."
	)

	var (
		cases []struct {
			fn   string
			got  string
			want string
		}
	)

	cases = []struct {
		fn   string
		got  string
		want string
	}{
		{"requestName", requestName("get_chat_member"), "GetChatMemberRequest"},
		{"exportedName", exportedName("set_chat_photo_url_id_ids_html_nft_rtl_fs"), "SetChatPhotoURLIDIDsHTMLNFTRTLFS"},
		{"camelWord_empty", camelWord(""), ""},
		{"fieldName", fieldName("chat_id"), "ChatID"},
		{"unionSliceElemType", unionSliceElemType("[]ChatMember"), "types.ChatMember"},
		{"normalizeType_file", normalizeType("File or string", "photo"), "types.File"},
		{"normalizeType_File", normalizeType("File", "photo"), "types.File"},
		{"normalizeType_time", normalizeType("time.Time", "until_date"), "types.Time"},
		{"normalizeType_chatid", normalizeType("Integer or string", "chat_id"), "types.ChatID"},
		{"normalizeType_markup", normalizeType("InlineKeyboardMarkup or ReplyKeyboardMarkup", "reply_markup"), "types.ReplyMarkup"},
		{"normalizeType_paid", normalizeType("InputPaidMediaPhoto or InputPaidMediaVideo", "media"), "[]types.InputPaidMedia"},
		{"normalizeType_media", normalizeType("InputMediaPhoto or InputMediaVideo", "media"), "[]types.InputMedia"},
		{"normalizeType_or", normalizeType("MessageId or bool", "x"), "types.MessageId"},
		{"normalizeType_slice", normalizeType("[]int64", "ids"), "[]int64"},
		{"normalizeSingle_builtin", normalizeSingle("any"), "any"},
		{"normalizeSingle_qualified", normalizeSingle("types.User"), "types.User"},
		{"normalizeSingle_plain", normalizeSingle("User"), "types.User"},
		{"resultSignature_boolMethod", resultSignature(method{Name: "checkBusinessAccountUsername", Returns: "bool"}), "(ret bool, err error)"},
		{"resultSignature_empty", resultSignature(method{Returns: ""}), "(err error)"},
		{"resultSignature_bool", resultSignature(method{Returns: "bool"}), "(err error)"},
		{"resultSignature_string", resultSignature(method{Returns: "string"}), "(ret string, err error)"},
		{"resultSignature_int64", resultSignature(method{Returns: "int64"}), "(ret int64, err error)"},
		{"resultSignature_msgid", resultSignature(method{Returns: "MessageId"}), "(ret types.MessageID, err error)"},
		{"resultSignature_slice", resultSignature(method{Returns: "[]User"}), "(ret []types.User, err error)"},
		{"resultSignature_obj", resultSignature(method{Returns: "Message"}), "(ret types.Message, err error)"},
		{"qualifyType_scalar", qualifyType("string"), "string"},
		{"qualifyType_obj", qualifyType("Message"), "types.Message"},
		{"structComment", structComment(method{Name: "getMe"}), "// GetMeRequest Параметры вызова GetMe.\n"},
		{"docFirstLine", docFirstLine(method{Name: "getMe"}), "Вызов метода Bot API getMe."},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf(tplWrong, tc.fn, tc.want, tc.got)
		}
	}
	if !isScalar("bool") || isScalar("User") || !isBuiltin("any") || isBuiltin("User") {
		t.Error("isScalar/isBuiltin() вернули неверный результат.")
	}
	if h, ok := unionSliceResultHelper("[]ChatMember"); !ok || h != "UnmarshalChatMember" {
		t.Error("unionSliceResultHelper([]ChatMember) не найден.")
	}
	if _, ok := unionSliceResultHelper("[]User"); ok {
		t.Error("unionSliceResultHelper([]User) не должен находить помощник.")
	}
	if _, ok := unionSliceResultHelper("ChatMember"); ok {
		t.Error("unionSliceResultHelper(ChatMember) без [] не должен находить помощник.")
	}
}

// TestImportsAndFieldLines Проверяет importsBlock, fieldLine и validateBlock.
func TestImportsAndFieldLines(t *testing.T) {
	const tplNoSub = "importsBlock(%v): ожидалась подстрока %q."

	var (
		m    method
		imp  string
		line string
	)

	// Все 4 ветви импортов.
	m = method{Params: []field{{Name: "q", GoType: "string", Required: true}}}
	if imp = importsBlock([]method{m}); !strings.Contains(imp, `"fmt"`) || strings.Contains(imp, `"encoding/json"`) {
		t.Errorf(tplNoSub, "fmt only", imp)
	}
	m = method{Returns: "ChatMember"}
	if imp = importsBlock([]method{m}); !strings.Contains(imp, `"encoding/json"`) || strings.Contains(imp, `"fmt"`) {
		t.Errorf(tplNoSub, "json only", imp)
	}
	m = method{Returns: "[]ChatMember", Params: []field{{Name: "q", GoType: "string", Required: true}}}
	if imp = importsBlock([]method{m}); !strings.Contains(imp, `"encoding/json"`) || !strings.Contains(imp, `"fmt"`) {
		t.Errorf(tplNoSub, "fmt+json", imp)
	}
	if imp = importsBlock(nil); !strings.Contains(imp, `import "github.com/webnice/tba/v11/types"`) {
		t.Errorf(tplNoSub, "types only", imp)
	}
	// fieldLine: необязательный скаляр -> указатель; слайс и интерфейс без указателя.
	if line = fieldLine(field{Name: "limit", GoType: "int32"}); !strings.Contains(line, "*int32") || !strings.Contains(line, "omitempty") {
		t.Errorf(tplNoSub, "optional scalar", line)
	}
	if line = fieldLine(field{Name: "ids", GoType: "[]int64"}); strings.Contains(line, "*[]int64") {
		t.Errorf(tplNoSub, "slice", line)
	}
	if line = fieldLine(field{Name: "markup", GoType: "ReplyMarkup"}); strings.Contains(line, "*types.ReplyMarkup") {
		t.Errorf(tplNoSub, "interface", line)
	}
	// validateBlock: без обязательных строк пусто, с обязательной строкой содержит проверку.
	if v := validateBlock(method{Params: []field{{Name: "id", GoType: "int64", Required: true}}}); v != "" {
		t.Errorf(tplNoSub, "no required strings", v)
	}
	if v := validateBlock(method{Name: "sendMessage", Params: []field{{Name: "text", GoType: "string", Required: true}}}); !strings.Contains(v, "func (r SendMessageRequest) Validate()") {
		t.Errorf(tplNoSub, "validate", v)
	}
}

// TestGenerateMethodBranches Проверяет все ветви генерации тела метода.
func TestGenerateMethodBranches(t *testing.T) {
	const tplSub = "generateMethod(%s): ожидалась подстрока %q."

	var (
		cases []struct {
			m   method
			sub string
		}
	)

	cases = []struct {
		m   method
		sub string
	}{
		{method{Name: "checkBusinessAccountUsername", Returns: "bool"}, "&ret"},
		{method{Name: "deleteMessage", Returns: "bool"}, "req, nil"},
		{method{Name: "getChatMember", Returns: "ChatMember"}, "types.UnmarshalChatMember(raw)"},
		{method{Name: "getChatAdministrators", Returns: "[]ChatMember"}, "types.UnmarshalChatMember(item)"},
		{method{Name: "getMe", Returns: "User"}, "&ret"},
	}
	for _, tc := range cases {
		if got := generateMethod(tc.m); !strings.Contains(got, tc.sub) {
			t.Errorf(tplSub, tc.m.Name, tc.sub)
		}
	}
}

// TestMainMethodsgen Проверяет генерацию файлов в изолированном рабочем каталоге.
func TestMainMethodsgen(t *testing.T) {
	const (
		tplFatal = "Подготовка теста: %v."
		tplGen   = "Сгенерированный файл %s не содержит %q."
	)

	var (
		dir string
		err error
	)

	dir = t.TempDir()
	t.Chdir(dir)
	if err = os.MkdirAll("schema", 0o755); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.MkdirAll("bot", 0o755); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if err = os.WriteFile(filepath.Join("bot", "manual.go"), []byte("package bot\nconst methodName = \"sendPhoto\"\nconst methodName = \"getMe\"\n"), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	doc := `{"methods":[
		{"name":"sendPhoto","section":"Available methods","returns":"Message","params":[{"name":"chat_id","goType":"Integer or String","required":true}]},
		{"name":"createNewStickerSet","section":"Stickers","returns":"bool","params":[]},
		{"name":"getMe","section":"Available methods","returns":"User","params":[]},
		{"name":"newStickers","section":"Stickers","returns":"[]ChatMember","params":[{"name":"name","goType":"string","required":true}]},
		{"name":"getMenu","section":"Available methods","returns":"MenuButton","params":[]},
		{"name":"alphaMethod","section":"Available methods","returns":"bool","params":[]}
	]}`
	if err = os.WriteFile(filepath.Join("schema", "bot-api.json"), []byte(doc), 0o600); err != nil {
		t.Fatalf(tplFatal, err)
	}
	// existingMethods при отсутствии каталога bot возвращает ошибку.
	if err = os.Rename("bot", "bot_hidden"); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if _, err = existingMethods(); err == nil {
		t.Error("existingMethods() без каталога bot не вернула ошибку.")
	}
	if err = os.Rename("bot_hidden", "bot"); err != nil {
		t.Fatalf(tplFatal, err)
	}
	main()
	for _, tc := range []struct {
		file string
		sub  string
	}{
		{"methods_available.go", "func (api *API) GetMenu("},
		{"methods_stickers.go", "func (api *API) NewStickers("},
	} {
		buf, err := os.ReadFile(filepath.Join("bot", tc.file))
		if err != nil {
			t.Fatalf(tplFatal, err)
		}
		if !strings.Contains(string(buf), tc.sub) {
			t.Errorf(tplGen, tc.file, tc.sub)
		}
	}
	// sendPhoto уже существует в manual.go и не перегенерируется.
	if _, err = os.Stat(filepath.Join("bot", "methods_upload.go")); !os.IsNotExist(err) {
		t.Error("Существующий метод sendPhoto не должен генерироваться повторно.")
	}
}

// TestMethodsgenFatal Проверяет ветки fatal через дочерний процесс.
func TestMethodsgenFatal(t *testing.T) {
	const tplWantErr = "Ожидалась ошибка дочернего процесса (%s)."

	var (
		dir string
		err error
	)

	if os.Getenv("GO_WANT_HELPER_PROCESS") == "1" {
		if err = os.Chdir(os.Getenv("METHODSGEN_WORKDIR")); err != nil {
			os.Exit(3)
		}
		main()
		os.Exit(0)
	}
	dir = t.TempDir()
	t.Chdir(dir)
	workdir, _ := os.Getwd()
	// Нет schema/bot-api.json -> fatal.
	if err = runMethodsGenHelper(workdir); err == nil {
		t.Errorf(tplWantErr, "missing schema")
	}
	// Некорректный JSON -> fatal.
	if err = os.MkdirAll("schema", 0o755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join("schema", "bot-api.json"), []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = runMethodsGenHelper(workdir); err == nil {
		t.Errorf(tplWantErr, "bad json")
	}
	// Валидная схема без каталога bot -> ошибка existingMethods.
	if err = os.WriteFile(filepath.Join("schema", "bot-api.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = runMethodsGenHelper(workdir); err == nil {
		t.Errorf(tplWantErr, "existingMethods")
	}
	// Неизвестная секция -> fatal.
	if err = os.WriteFile(filepath.Join("schema", "bot-api.json"), []byte(`{"methods":[{"name":"x","section":"Unknown"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll("bot", 0o755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join("bot", "existing.go"), []byte("package bot\nconst methodName = \"getMe\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = runMethodsGenHelper(workdir); err == nil {
		t.Errorf(tplWantErr, "unknown section")
	}
	// Ошибка форматирования исходника -> fatal в formatSource.
	if err = runFormatFatalHelper(); err == nil {
		t.Errorf(tplWantErr, "formatSource")
	}
	// Ошибка записи сгенерированного файла (каталог с именем .go) -> fatal.
	if err = os.WriteFile(filepath.Join("schema", "bot-api.json"), []byte(`{"methods":[{"name":"miscMethod","section":"Details heading","returns":"bool","params":[]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Join("bot", "methods_misc.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err = runMethodsGenHelper(workdir); err == nil {
		t.Errorf(tplWantErr, "write file")
	}
}

// runMethodsGenHelper Запускает main() methodsgen в дочернем процессе.
func runMethodsGenHelper(workdir string) (err error) {
	cmd := exec.Command(os.Args[0], "-test.run=TestMethodsgenFatal")
	cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1", "METHODSGEN_WORKDIR="+workdir)
	cmd.Dir = workdir
	// Вывод дочернего процесса глушится: fatal-сценарий печатает штатное
	// сообщение об ошибке, которое сбивает с толку при прогоне.
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	return cmd.Run()
}

// runFormatFatalHelper Вызывает formatSource с невалидным Go-кодом в дочернем процессе.
func runFormatFatalHelper() (err error) {
	cmd := exec.Command(os.Args[0], "-test.run=TestFormatSourceFatalHelper")
	cmd.Env = append(os.Environ(), "GO_WANT_FORMAT_FATAL=1")

	return cmd.Run()
}

// TestFormatSourceFatalHelper Вспомогательный процесс для проверки fatal в formatSource.
func TestFormatSourceFatalHelper(t *testing.T) {
	if os.Getenv("GO_WANT_FORMAT_FATAL") != "1" {
		t.Skip("Вспомогательный процесс.")
	}
	formatSource([]byte("package broken\nfunc {"))
}
